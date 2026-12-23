"""Fit Belgian NGI Top10Vector roads to the compressed Ardennes scenario."""

import argparse
import itertools
import json
import sqlite3
from collections import Counter
from pathlib import Path

import networkx as nx
import numpy as np
from scipy.interpolate import LinearNDInterpolator
from scipy.spatial import cKDTree
from shapely import LineString, from_wkb

DOCS = Path(__file__).resolve().parents[1] / "docs/ardennes_campaign"
SCALE = np.array([71500, 111200])


def network(path):
    graph = nx.Graph()
    with sqlite3.connect(path.resolve().as_uri() + "?mode=ro", uri=True) as db:
        rows = db.execute("""
            SELECT shape, roadstatus FROM rtree_RO_roadsegment_shape
            JOIN RO_roadsegment ON fid=id
            WHERE maxx>4.7 AND minx<6.45 AND miny<50.72 AND maxy>49.45
            AND opstate=1 AND roadstatus BETWEEN 3 AND 6 ORDER BY fid
        """)
        for data, status in rows:
            # GeoPackage header followed by an optional bounding envelope.
            offset = 8 + (0, 32, 48, 48, 64)[(data[3] >> 1) & 7]
            points = np.round(np.asarray(from_wkb(data[offset:]).coords)[:, :2] * SCALE, 1)
            a, b = tuple(points[0]), tuple(points[-1])
            if a == b:
                continue
            cost = LineString(points).length * [1, 1.04, 1.2, 1.5][status - 3]
            if not graph.has_edge(a, b) or cost < graph[a][b]["cost"]:
                graph.add_edge(a, b, cost=cost, points=points)
    return graph.subgraph(max(nx.connected_components(graph), key=len)).copy()


def build(data, graph):
    places = {p["id"]: p for p in data["lieux"]}
    nodes = list(graph)
    tree = cKDTree(nodes)
    anchors = {}
    for key, p in places.items():
        dist, i = tree.query([p["lon"], p["lat"]] * SCALE)
        if dist <= 650 and nodes[i] not in anchors.values():
            anchors[key] = nodes[i]
    project = LinearNDInterpolator(list(anchors.values()),
                                   [[places[k]["x"], places[k]["y"]] for k in anchors])
    # Store each shared section once, splitting at every branch.
    selected = nx.Graph()
    fallback = []
    audit = []
    for road in data["routes"]:
        start, end = road["de"], road["vers"]
        a, b = anchors.get(start), anchors.get(end)
        width = 8 if road["classe"] == 1 else 5
        reason = "outside snap range"
        if a and b:
            path = nx.shortest_path(graph, a, b, weight="cost")
            edges = list(itertools.pairwise(path))
            cost = nx.path_weight(graph, path, "cost")
            reason = "detour"
            if cost < np.linalg.norm(np.subtract(a, b)) * 2.4:
                reason = "outside control mesh"
                if all(np.isfinite(project(graph[u][v]["points"])).all() for u, v in edges):
                    for u, v in edges:
                        selected.add_edge(u, v, width=max(width, selected.get_edge_data(u, v, {}).get("width", 0)))
                    reason = "NGI"
        audit.append([start, end, reason])
        if reason != "NGI":
            fallback.append((width, road["points"]))
    ends = set(anchors.values()) | {p for p, d in selected.degree if d != 2}
    for node in selected:
        if len({s["width"] for s in selected[node].values()}) > 1:
            ends.add(node)
    lines = []
    for a in sorted(ends & set(selected)):
        while selected.degree[a]:
            u, v = a, next(iter(selected[a]))
            width = selected[u][v]["width"]
            points = []
            while True:
                segment = graph[u][v]["points"]
                points.extend(segment if tuple(segment[0]) == u else segment[::-1])
                selected.remove_edge(u, v)
                if v in ends:
                    break
                u, v = v, next(iter(selected[v]))
            lines.append((width, project(points)))
    assert not selected.number_of_edges()
    result = []
    for width, points in lines + fallback:
        line = LineString(points).simplify(3)
        coords = np.rint(line.coords).astype(int).tolist()
        if coords[0] != coords[-1]:
            result.append({"width": width, "points": coords})
    return {"links": audit, "roads": result}


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("geopackage", type=Path)
    args = parser.parse_args()
    scenario = json.loads((DOCS / "carte_ardennes.json").read_text())
    output = build(scenario, network(args.geopackage))
    print(Counter(link[2] for link in output["links"]))
    (DOCS / "roads.json").write_text(json.dumps(output, separators=(",", ":")) + "\n")

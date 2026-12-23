"""Build the offline campaign road layer from IGN ROUTE 500. See roads.md."""

import argparse
import itertools
import json
import math
import re
from pathlib import Path

import networkx as nx
import numpy as np
import shapefile
from pyproj import Transformer
from scipy.interpolate import LinearNDInterpolator
from scipy.sparse.csgraph import dijkstra
from scipy.spatial import Delaunay, cKDTree
from shapely.geometry import LineString, Polygon
from shapely.prepared import prep

ROOT = Path(__file__).resolve().parents[1]
DOCS = ROOT / "docs/normandie_campaign"
# Approximate metres per degree at 49 degrees, used only for route selection.
METRES = np.array([73000, 111000])


def read_ign(path):
    # The 2021 DBF contains Windows-1252 text despite the supplied CPG.
    db = shapefile.Reader(str(path), encoding="cp1252")
    to_ll = Transformer.from_crs(2154, 4326, always_xy=True).transform
    records = []
    for item in db.iterShapeRecords(bbox=[310000, 6770000, 620000, 6980000]):
        r = item.record
        lon, lat = to_ll(*zip(*item.shape.points))
        if -2.05 < lon[0] < 1.98 and 48.33 < lat[0] < 49.78:
            records.append(
                (
                    r.NUM_ROUTE,
                    r.VOCATION,
                    r.NB_CHAUSSE,
                    r.CLASS_ADM,
                    r.ACCES,
                    list(zip(lon, lat)),
                )
            )
    return records


def network(records):
    # Follow the old through roads where the modern route bypasses a town.
    graph = nx.Graph()
    for ref, kind, lanes, category, access, points in records:
        if (
            kind in ("Type autoroutier", "Bretelle")
            or lanes != "1 chaussée"
            or category == "Autoroute"
        ):
            continue
        if access != "Libre" or points[0] == points[-1]:
            continue
        width = (
            7
            if kind == "Liaison principale"
            else 6
            if kind == "Liaison régionale"
            else 5
        )
        length = sum(
            math.hypot((a[0] - b[0]) * 73000, (a[1] - b[1]) * 111000)
            for a, b in itertools.pairwise(points)
        )
        cost = length * {7: 1, 6: 1.07, 5: 1.18 if ref else 1.5}[width]
        a, b = points[0], points[-1]
        if not graph.has_edge(a, b) or cost < graph[a][b]["cost"]:
            graph.add_edge(a, b, cost=cost, width=width, points=points, ref=ref)
    keep = max(nx.connected_components(graph), key=len)
    graph.remove_nodes_from(set(graph) - keep)
    return graph


def controls(game, nodes):
    # The scenario places name sectors, not necessarily crossroads. Pin M07
    # to the D220 through Authie and its junction with D22 at Buron (7F/1).
    fixes = {
        "AUTHIE": (-0.4313, 49.2066),
        "BURON": (-0.4210, 49.2184),
        "ARDENNE": (-0.4103, 49.1984),
    }
    places = {p["id"]: p for p in game["lieux"] if p["id"] != "STMARCOUF"}
    places["BUISSONS"] = {"lon": -0.420779, "lat": 49.236227, "x": 25180, "y": 19350}
    tree = cKDTree(nodes * METRES)
    anchors = {}
    for key, p in places.items():
        ll = fixes.get(key, (p["lon"], p["lat"]))
        _, nearest = tree.query(ll * METRES, 12)
        anchors[key] = next(i for i in nearest if i not in anchors.values())
    xy = np.array([(p["x"], p["y"]) for p in places.values()])
    return anchors, xy


def projection(ll, xy):
    # Extend the control mesh beyond the outer towns to support coast roads.
    border = []
    for x, y in ll:
        border.extend([(x, 48.2), (x, 49.9), (-2.2, y), (2.1, y)])
    border = np.unique(border, axis=0)

    def extend(axis):
        a = ll[:, axis]
        order = np.argsort(a)
        return np.interp(border[:, axis], a[order], xy[order, axis])

    bounds = np.column_stack((extend(0), extend(1)))
    bounds[border[:, 0] == -2.2, 0] = -4500
    bounds[border[:, 0] == 2.1, 0] = 43500
    bounds[border[:, 1] == 48.2, 1] = -3600
    bounds[border[:, 1] == 49.9, 1] = 33400
    return LinearNDInterpolator(
        np.vstack((ll, border)) * METRES, np.vstack((xy, bounds))
    )


def links(game, ll, names):
    # Use the scenario itineraries to select corridors, never as geometry.
    wanted = set()
    for route in game["routes"].values():
        wanted.update(itertools.pairwise(route))
    for tri in Delaunay(ll * METRES).simplices:
        for i, j in zip(tri, np.roll(tri, 1)):
            if np.linalg.norm((ll[i] - ll[j]) * METRES) < 28000:
                wanted.add((names[i], names[j]))
    wanted.update(
        [
            ("AUTHIE", "BURON"),
            ("BURON", "BUISSONS"),
            ("BURON", "CAEN"),
            ("AUTHIE", "ARDENNE"),
            ("BERNIERES", "BRETTEVILLE"),
            ("LEHAVRE", "ROUEN"),
            ("COUTANCES", "AVRANCHES"),
        ]
    )
    return sorted(wanted)


def select(graph, anchors, wanted):
    # Union of actual shortest paths. A stretch used by several missions
    # survives once, with its bends and all shared intersections intact.
    matrix = nx.to_scipy_sparse_array(graph, weight="cost", format="csr")
    matrix.indices = matrix.indices.astype("int32")
    matrix.indptr = matrix.indptr.astype("int32")
    result = nx.Graph()
    points = list(graph)
    for name in sorted({a for a, _ in wanted}):
        source = anchors[name]
        _, prev = dijkstra(matrix, indices=source, return_predecessors=True)
        for a, b in wanted:
            if a != name:
                continue
            j = anchors[b]
            while j != source:
                i = prev[j]
                assert i >= 0
                result.add_edge(points[i], points[j], **graph[points[i]][points[j]])
                j = i
    return result


def chains(graph, anchors):
    # Coalesce shape records at degree-two vertices before simplifying.
    keep = set(anchors) | {p for p in graph if graph.degree(p) != 2}
    seen = set()
    for a in sorted(keep):
        for b in sorted(graph[a]):
            if (a, b) in seen:
                continue
            path = [a]
            lengths = {5: 0, 6: 0, 7: 0}
            p, q = a, b
            while True:
                seen.update([(p, q), (q, p)])
                edge = graph[p][q]
                line = edge["points"]
                lengths[edge["width"]] += edge["cost"]
                path.extend(line[1:] if line[0] == p else line[-2::-1])
                if q in keep:
                    break
                p, q = q, next(v for v in graph[q] if v != p)
            yield max(lengths, key=lengths.get), path


def generate(records):
    game = json.loads((DOCS / "normandie_carte_donnees.json").read_text())
    graph = network(records)
    nodes = np.array(list(graph))
    anchors, xy = controls(game, nodes)
    ll = nodes[list(anchors.values())]
    wanted = links(game, ll, list(anchors))
    # On sheet 6F/2 the main east-west road crosses the Vire just
    # west of Airel. Align that bridge with the scenario river so the
    # minor roads west of the river do not become false crossings.
    tree = cKDTree(nodes * METRES)
    for name, lon, lat, x, y in (
        ("STJEAN_SOUTH", -1.1357, 49.2189, 11222, 18863),
        ("VIRE_BRIDGE", -1.0903, 49.2210, 11490, 18920),
        ("AIREL", -1.0797, 49.2181, 11620, 18840),
        ("AIREL_NORTH", -1.0798, 49.2385, 11650, 19500),
    ):
        anchors[name] = tree.query(np.array([lon, lat]) * METRES)[1]
        xy = np.vstack((xy, [x, y]))
    wanted.extend(
        [
            ("STJEAN", "STJEAN_SOUTH"),
            ("STJEAN_SOUTH", "VIRE_BRIDGE"),
            ("VIRE_BRIDGE", "AIREL"),
            ("AIREL", "AIREL_NORTH"),
        ]
    )
    ll = nodes[list(anchors.values())]
    warp = projection(ll, xy)
    # Provide access to remote staging areas along real feeder roads.
    # Keep these junctions at their projected positions, even if the last
    # few metres to the rendezvous must be driven across a field.
    projected = warp(nodes * METRES)
    projected[~np.isfinite(projected)] = -1e6
    junctions = cKDTree(projected)
    places = cKDTree(xy)
    terminals = []
    names = list(anchors)
    for mission in game["missions"]:
        start = mission["start_xy"]
        distance, nearby = places.query(start, 2)
        if mission["phase"] == 1 or distance[0] < 250:
            continue
        _, index = junctions.query(start)
        if index in anchors.values():
            continue
        name = mission["id"]
        anchors[name] = index
        terminals.append(index)
        wanted.extend((name, names[j]) for j in nearby)
    roads = select(graph, anchors, wanted)
    # Complete the two cross roads visible on the Caen sheet (7F/1),
    # including the turn to Gruchy between Authie and Buron.
    for a, b, edge in graph.edges(data=True):
        if edge["ref"] in ("D126", "D22") and all(
            -0.46 < x < -0.40 and 49.20 < y < 49.24 for x, y in (a, b)
        ):
            roads.add_edge(a, b, **edge)
    controls_xy = set(map(tuple, xy.tolist()))
    controls_xy.update(map(tuple, np.rint(projected[terminals]).astype(int).tolist()))
    shore = (ROOT / "src/sim/coast.go").read_text()
    coast = [(int(x), 30000 - int(y)) for x, y in re.findall(r"{(\d+), (\d+)}", shore)]
    sea = prep(Polygon(coast + [(36310, 30000), (0, 30000)]).buffer(0))
    # Never build across an inlet on the game's simplified coastline.
    network_xy = nx.Graph()
    for width, line in chains(roads, map(tuple, nodes[list(anchors.values())])):
        points = warp(np.asarray(line) * METRES)
        route = LineString(points).simplify(4, preserve_topology=False)
        coords = list(map(tuple, np.rint(route.coords).astype(int).tolist()))
        for a, b in itertools.pairwise(coords):
            if a != b and not sea.intersects(LineString([a, b])):
                network_xy.add_edge(a, b, width=width)
    main = max(nx.connected_components(network_xy), key=len)
    assert controls_xy <= main, controls_xy - main
    network_xy.remove_nodes_from(set(network_xy) - main)

    # Collapse tiny junctions and modern traffic islands below tank scale.
    small = nx.Graph()
    for a, b in network_xy.edges:
        if math.dist(a, b) < 15:
            small.add_edge(a, b)
    merged = {}
    for cluster in nx.connected_components(small):
        fixed = cluster & controls_xy
        if len(fixed) > 1:
            continue
        center = tuple(round(sum(axis) / len(cluster)) for axis in zip(*cluster))
        center = next(iter(fixed), center)
        if max(math.dist(center, p) for p in cluster) < 28:
            merged.update(dict.fromkeys(cluster, center))
    final = nx.Graph()
    for a, b, width in network_xy.edges(data="width"):
        a, b = merged.get(a, a), merged.get(b, b)
        if a != b and not sea.intersects(LineString([a, b])):
            final.add_edge(a, b, width=width, points=[a, b], cost=math.dist(a, b))
    # Remove stray stubs left by coastline clipping.
    leaves = [v for v in final if final.degree(v) == 1 and v not in controls_xy]
    while leaves:
        v = leaves.pop()
        for u in list(final[v]):
            if final.degree(u) == 2 and u not in controls_xy:
                leaves.append(u)
        final.remove_node(v)
    assert nx.is_connected(final) and controls_xy <= set(final)
    output = []
    for width, line in chains(final, controls_xy):
        output.append(
            json.dumps({"width": width, "points": line}, separators=(",", ":"))
        )
    print(
        f"{len(anchors)} anchors, {len(output)} roads, {final.number_of_edges()} segments"
    )
    (DOCS / "roads.json").write_text("[\n" + ",\n".join(output) + "\n]\n")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("shp", type=Path)
    args = parser.parse_args()
    generate(read_ign(args.shp))

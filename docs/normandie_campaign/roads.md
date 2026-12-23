# Normandy roads

The tactical map, 3D terrain, vehicle speed, route orders and roadside buildings share one road network. The map shows main roads in red, regional routes in ochre and local roads in brown. Zoom in to see town lanes.

[Player manual](../manual.md) · [Normandy missions and camps](campaign.md)

## Sources and limits

[roads.json](roads.json) contains road centerlines adapted from **IGN, ROUTE 500®, edition of 3 November 2021**, distributed under the [Licence Ouverte / Open Licence](https://www.etalab.gouv.fr/licence-ouverte-open-licence/). The [IGN dataset description](https://www.data.gouv.fr/datasets/route-500-r) explains the coverage. The game embeds the derived file and needs no network connection.

Two War Office maps from the GSGS 4250 series at 1:50,000 served as visual checks. The road numbers below identify the corresponding modern routes.

- [7F/1 Caen, second edition, 1943](https://www.normandywarguide.com/archives/map-7f1) shows one road between Authie and Buron. Follow the D220 northeast across the D126 crossroads toward Buron. The northwest branch leads toward Gruchy. The D22 meets the route at Buron.
- [6F/2 Saint-Lô, third edition, 1943](https://www.normandywarguide.com/archives/map-6f2) shows the east-west road crossing the Vire just west of Airel. The D8 continues to the north-south road south of Saint-Jean-de-Daye. Additional control points align this crossing with the campaign river.

The modern survey can still include postwar realignments and bypasses. The campaign compresses different regions by different amounts to fit a 42 × 30 km world. Distances, angles, road widths and river crossings are approximate. Small streets inside settlements are generated. The game adds the engineer crossings at Mantes and Vernon for M41 and M43. It moves the M12 and M22 rendezvous 30 game meters east onto dry ground. Original scenario files and place coordinates remain unchanged.

## Building the network

1. Read the IGN road layer in Lambert-93 and convert its geometry to WGS 84. Exclude motorways, ramps, divided roads and restricted access. Weight routes by length and favor through roads.
2. Match mainland landmarks to distinct junctions. Select paths for the campaign itineraries, neighboring locations and staging areas. Multiple itineraries share each road segment.
3. Fit the selected lines to the campaign using piecewise linear interpolation between control points. Simplify between junctions with a tolerance of four game meters, merge small traffic islands and clip roads against the campaign coast. Check that the mainland network remains connected.
4. At game startup, add town streets and the two engineer crossings. Split the network at intersections. Recalculate pending platoon routes when opening a campaign saved with the previous network.

## Reproduction

Run these commands from the repository root with Python 3.12 and 7-Zip. Only maintainers regenerating the data need these tools. The source archive and extracted files stay under `.local/`.

```sh
mkdir -p .local/roads
python3 -m venv .local/roads/venv
.local/roads/venv/bin/python -m pip install numpy==1.26.4 scipy==1.11.4 networkx==3.7 pyproj==3.8.0 pyshp==3.2.0 shapely==2.2.0
edition=ROUTE500_3-0__SHP_LAMB93_FXX_2021-11-03
curl -fL "https://data.geopf.fr/telechargement/download/ROUTE500/$edition/$edition.7z" -o .local/roads/route500.7z
echo "1e1255eb84d3cd8815b5124be9b5159e1828b606f5097843e99c1a7cf445abed  .local/roads/route500.7z" | sha256sum -c -
7z e -y .local/roads/route500.7z -o.local/roads -r 'TRONCON_ROUTE.*'
.local/roads/venv/bin/python tools/build_roads.py .local/roads/TRONCON_ROUTE.shp
go test ./src/sim
```

The archive declares UTF-8 in the CPG file. The DBF uses Windows-1252, so the reader explicitly selects that encoding and may report a warning.

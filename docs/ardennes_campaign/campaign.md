# The Ardennes campaign

Choose **New campaign → Ardennes**, select an operation and open **View mission orders**. You can start at any of the 38 operations. Both campaign and standalone missions open **Prepare platoon**. Choose two to nine vehicles and the crew you will drive. The host confirms the platoon in LAN play. Extra players can observe. The default loadout always meets the requirements.

Operations follow the sectors in the scenario, so dates sometimes move backwards. For a forward move with the same command, drive to the marked assembly point or use fast travel. A new sector or an earlier date opens preparation through the report. Returning crews retain their own experience. Supplies and reports apply only to the corresponding sector and dates. Older saves finish the current operation with its original orders.

![A Sherman follows the lead tank's tracks through Bastogne during a snow shower](bastogne.png)

## First sorties

In A01, the first platoon vehicle within 120 m of Höfen brings the first pair of StuGs forward. They move out within 15 seconds. The next pair follows within 90 seconds, or within 10 seconds once all active enemy armor is destroyed. If the platoon stays away, the StuGs move out at minutes four and eight. The final hold requires a tank within 58 m of the flag and no enemies inside that circle.

A03 and A34 also advance reinforcements when the platoon reaches the objective. A24 retains its scheduled night attack. Visibility, terrain and distance affect when you see them.

| Operation | Suggested approach |
|---|---|
| A01 · The Monschau line | Send both Shermans to Höfen. The two American 3-inch guns cover the eastern approach. Watch for StuG IIIs from the northeast and then the south. Destroy six armored vehicles, then hold the flag with a tank for 30 uninterrupted seconds. An enemy occupation lasting one minute ends the operation. |
| A02 · The twin villages | Moving within 120 m of Krinkelt or destroying the three Jagdpanzer IVs southeast of the flag triggers an attack from the northeast. Two M10 Wolverines move north and report armor by radio. Engage the two Panzer IVs with your Shermans and flank the three Panthers to hit their sides. After eight kills, bring two platoon tanks back to Elsenborn. |
| A05 · Stavelot fuel dump | Protect at least eight of the twelve fuel stocks, secure the depot and hold a tank within 85 m of the eastern bridge for 30 seconds. Clear the deck and press **H**. The second crossing stays open. |
| A08 · Disguised Panthers | The M36 covers the western road. **H** challenges visible vehicles. Genuine M10s halt, answer and move on with a green check. Infiltrators keep driving and receive a red target marker. Use **B** to inspect a single vehicle if the radio is down. Let both M10s through unhurt for a bonus. |
| A10 · The Salm crossing | Cover the Commanster road. Poteau is a separate approach. Use **H** to recall the rear guard. After ten trucks clear the west exit, keep a tank there, clear the deck and press **H** again to demolish it. Repeat only if you accept leaving allies behind. Saving twelve earns extra recovery support. |
| A14 · Relieve Task Force Hogan | Meet the column in Marcouray with a Jeep. Drive north for Beffe or west for Hotton. Keep a Jeep within 350 m of each group. Another Jeep can take over. An M3 can carry one group at a time with **M**. Bring six groups to Soy. Use **Y** during quiet stretches in solo play. |
| A22 · Team Desobry at Noville | Approach within 220 m of Noville. Check Foy for StuGs as the fog lifts. Get two infantry groups and two player vehicles, including a tank, to Foy. The two supporting M18s withdraw separately. |
| A23 · Magéret and Neffe | Screen the convoy from Longvilly or approach Neffe to release the radio team. Bring four trucks or the radio team to Bastogne and regroup there. Saving both brings a battery and earlier warnings on later dates. |
| A26 · The relief corridor | Protect the Martelange crossing within 100 m for 45 seconds. Let a truck cross and open the Warnach and Bigonville roads in either order. |
| A28 · Cobra King breaks through | Break through from Clochimont to Bastogne with the Jumbo in slot 1 in under five minutes. Watch the first supply trucks and ambulances after the breakthrough. Press **Enter** for the report. |
| A31 · Ambush at Lutrebois | Protect the supply road to Bastogne. Clear any penetration at Assenois within a minute and get two trucks through. |
| A32 · Tigers at Wardin | Press **4** to drive the M24 Chaffee. Scout for a flank and avoid frontal shots against Tiger IIs with the 75 mm gun. |
| A36 · Link up at Houffalize | Approach within 500 m with a working radio Jeep. Meet the incoming formation with a tank and that Jeep within 58 m. |

**Winter mission order** defaults to **H** in the vehicle and on the map. Change it in **Settings → Battle**. **M** remains the separate passenger control.

Use **Tab** to command the platoon. Map cells are 2 km wide with A1 in the northwest and N13 in the southeast. Blue, red and ochre dots show Allied, German and contested places for the current phase. The numbered crews are under your control. Small friendly dots at close zoom are independent support. The dashed outline shows the Bastogne pocket during the siege. Arrows mark recent friendly passages and road closures. Hover over the arrowhead for the place, reporting unit and elapsed mission time. Reports expire after five minutes. The map shows reported enemy contacts. A destruction order marks the general target area and counts qualifying losses across the battlefield.

For a capture, move a tank within 58 m of the flag and clear enemy units within 150 m. Specialist orders use the area shown on the map. The map reports progress. All operations require at least one surviving player tank. The briefing lists additional loss conditions.

The winter vehicle park at the base uses **Camps → Manage squad**. The M24 is available there throughout the campaign and starts in A32, A33 and A35–A38. Camps can replace vehicles without changing the order of the numbered crews. Each new operation supplies its own platoon. The campaign retains scores, losses and the history of earlier fighting. Damage and wrecks dated later than the current battle stay hidden.

**Resume campaign** uses `ardennes.json` and its backup. Normandy keeps its own save and unlocks. For a preview that leaves campaign saves untouched, run the following from the repository root.

```sh
make native
./bin/track-attack -ardennes 32 -screen mounted
```

## Winter rules and reuse

The [scenario adapter](../../src/sim/ardennes.go) loads the original JSON and the separate road layer once. It uses the same atlas, tile cache, town streets, roadside lots, path planner, crew orders, weapons, support calls and save format as Normandy. Winter operations have separate IDs, English [field orders](../../src/sim/winter_brief.go), [movement](../../src/sim/winter_march.go), [mission rules](../../src/sim/winter_objectives.go) and [legacy orders](../../src/sim/ardennes_orders.go) and a separate save slot. Original scenario files stay unchanged.

- The 28 × 26 km battlefield contains 173 places, 19 rivers and 364 woodland polygons. The ground stays flat. Roads cut corridors through the woods. Vehicles can use the first 15 m of a wooded edge, while infantry can go deeper. Direct fire and observation stop after about 30 m of continuous woods, sampled at 5 m intervals.
- Secondary roads give 75% of main-road speed. In phases 4 and 5, road speed falls to 70% and braking takes longer. Off-road speed ranges from 35% to 55% depending on the operation. The driver plans for the extra stopping distance.
- Check the weather beside the clock on the tactical map. **SNOW** can turn into a **BLIZZARD** with larger flakes that cut visibility to 250 m or less at its peak. When the sky clears, sunlight returns during the day and the ground stays covered in snow.
- In A12, A16, A17, A27, A31, A37 and A38, wait for **CLEAR** on the map to call in aircraft. Snow and darkness prevent new strikes. An aircraft already on its attack run finishes the pass.
- Paired track marks last two simulated minutes and reset on reload. Breath appears intermittently at the exposed tank gun mount.
- The [winter scenery](../../src/winter_scene.go) uses layered fir trees, stone houses, steep snow-covered roofs, barns and churches. The [vehicle meshes](../../src/winter_vehicles.go) use the existing chassis and gun parts with a winter finish. The encyclopedia includes all eight requested additions.

| German equipment | Operations | Game behavior |
|---|---|---|
| Hetzer | A03, A09 | Limited gun traverse |
| Brummbär | A03 | Heavy assault gun |
| Wirbelwind | A07 | Rapid quad 20 mm ground fire |
| Nebelwerfer | A11, A30 | Six-round indirect salvo |
| Wespe | A15 | Indirect 105 mm fire |
| Grille | A27 | Indirect 150 mm fire |
| Hummel | A32 | Indirect 150 mm fire |

## Scenario adaptations

The game uses the supplied German and Allied group locations, moving blocked starting positions to nearby passable ground. A03 and A09 include two and six extra armored vehicles respectively to make their destruction quotas attainable. Additional batteries allow the new equipment to appear in the field. These placements and weapon values are gameplay choices.

The operation list implements a sequence of battles. Phase control and front lines are snapshots. A continuous strategic calendar, the full settlement garrison table and a separate free campaign remain outside this implementation. Some historical variants share a chassis or gun. The fuel stocks use truck models. Convoys leave the simulation when the road is secured, and evacuation groups travel off-map with the escort. Some historical conditions use simpler capture, survival and return checks. For example, A24 counts ten Panzer IV losses across both waves and A30 requires securing both garrison sites. The map derives bridges from road and river intersections. Only A05 and A10 script demolition. The original 86 crossings have not been individually realigned to the new roads.

## Campaign references

The [original scenario specification](carte_ardennes_specification.md) and [campaign map](carte_ardennes_sherman_m4.png) accompany the [scenario data](carte_ardennes.json). They document the supplied mission layouts and starting positions.

### Historical references

- Hugh M. Cole, [*The Ardennes: Battle of the Bulge*](https://history.army.mil/portals/143/Images/Publications/catalog/7-8.pdf), U.S. Army Center of Military History. For A01, see [the defense of Höfen on 18 December 1944 (PDF page 146)](https://history.army.mil/portals/143/Images/Publications/catalog/7-8.pdf#page=146). Cole describes how the 612th Tank Destroyer Battalion used its 3-inch guns against German armor.

## Road sources and regeneration

The French [IGN ROUTE 500® product description](https://geoservices.ign.fr/sites/default/files/2021-12/DC_ROUTE500_3-0.pdf) describes coverage in France. For the Belgian sector the road builder uses the National Geographic Institute of Belgium's [Top10Vector - Road network](https://publish.geo.be/geonetwork/srv/api/records/03417a9e-ef77-4da7-ba1d-116912c0c49a). See the [attribution and CC BY 4.0 notice](../../licenses/ardennes-roads.md). This modern reference helps recover road geometry. It cannot verify the alignment of a road in December 1944.

The [builder](../../tools/ardennes_roads.py) snaps unique place anchors within 650 m of an eligible network node, routes with a preference for main roads and projects the result into the scenario's nonuniform compressed coordinates. Shared segments are merged. Geometry is simplified to a 3 m tolerance. The game embeds the result and runs offline.

The `links` array in [roads.json](roads.json) records the source for every pair of endpoints. Of 303 links, 182 use adapted NGI geometry. The remaining 121 use the supplied geometry, including cross-border routes. Of these, 103 lack a qualifying anchor, 15 leave the projection mesh and 3 exceed the detour threshold. The road tests check connectivity between all 173 locations and routes between consecutive objectives. They also drive the Bastogne–Foy and Clochimont–Bastogne approaches without opposition.

To reproduce the layer, download the [EPSG 4326 GeoPackage archive](https://ac.ngi.be/remoteclient-open/ngi-standard-open/Vectordata/Top10Vector/Top10Vector-RoadNetwork/03417a9e-ef77-4da7-ba1d-116912c0c49a_geopackage+sqlite3_4326.zip) as `roads.zip` in a scratch directory. The archive used on 23 December 2026 had SHA-256 `9f74911f2de9f20e8288968be0609082ecfb23e0b3cd73ee5d850da3e50039a3`. The provider may update the file. The commands below assume Python 3.12 and a scratch directory at `.local/arden`.

```sh
python3 -m zipfile -e .local/arden/roads.zip .local/arden
python3 -m venv .local/arden/env
.local/arden/env/bin/python -m pip install networkx==3.7 numpy==2.5.5 scipy==1.18.1 shapely==2.2.0
.local/arden/env/bin/python tools/ardennes_roads.py .local/arden/roadnetwork_4326.gpkg
go test ./...
```

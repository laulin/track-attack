# A living winter front for the Ardennes

Design proposal for the 38 operations. The [campaign guide](ardennes_campaign/campaign.md) describes the current game. This proposal applies the [campaign design guide](campaign_design.md) to the winter theater. All new actions, thresholds and consequences below are gameplay proposals.

**The question at a crossroads is who still needs this road, in which direction, and for how long.** Early in the campaign the player buys time for units falling back. Around Bastogne the player decides which isolated force to reach. During the counteroffensive the same roads carry relief columns in one direction and retreating Germans in the other.

## Implementation and verification

New starts use [winter preparation](../src/sim/winter_assembly.go). The scenario adapter still reads the supplied maps. [Modified orders](../src/sim/winter_brief.go) are applied to a local operation copy, leaving older saves on their original rules through the next handover. See the [campaign guide](ardennes_campaign/campaign.md) for the controls and current thresholds.

The [deployment script](../src/sim/winter_front.go) assigns real units to routes. [Movement](../src/sim/winter_march.go) and [objective checks](../src/sim/winter_objectives.go) share their state across the host, replicas and disk saves. January follows December in the scenario calendar. The pocket outline and recent passage arrows are independent of estimated territorial control. The Born staging marker is a gameplay waypoint added to the approach.

[Campaign tests](../src/sim/winter_front_test.go) cover the preparation chain, maximum rosters, road legs, crossing, identification, rescue decisions, the relief scene and the final retreat. The route tests remove opposition and move the player crews to the relevant checkpoints. The columns have to reach their destinations under their own power. [Opening tests](../src/sim/winter_balance_test.go) keep opposition active while the player waits one minute. The [LAN test](../src/lan/lan_test.go) exercises a guest order at Vielsalm.

The sections below preserve the original design and observations before implementation. The operation guide is the reference for playable rules.

## Original baseline

The [playable orders](../src/sim/ardennes_orders.go) contain 79 mandatory tasks. Of the 38 opening tasks, 23 count destroyed units and 10 require a capture. A05 and A10 use a 30-second hold for demolition. In A10 and A23, surviving trucks leave the simulation when the first objective is secured. A14 tracks the correct escort Jeep on the return trip, but the rescued groups disappear at pickup.

A02 already points the way. Two independent M10s move around Krinkelt and report armor they can see. Extend that relationship between allies, terrain and information. Preserve straightforward tank engagements between demanding operations.

The [scenario](ardennes_campaign/carte_ardennes.json) supplies 21 movement axes, a Bastogne pocket outline, named crossings and group roles. The [adapter](../src/sim/ardennes.go) currently places groups from their type, side, count and coordinates. Use the extra material as authoring references. Verify actual routes against the [playable roads](ardennes_campaign/roads.json) and winter pathfinding.

## First playable operation — A10, the Salm crossing

At Vielsalm a traffic controller waves through an ambulance. Two squads of the 82nd guard the bridge. The player hears the first vehicles starting at Commanster. A report arrives from Poteau that armor is moving in from Recht. The convoy is already moving when the player opens the map.

```text
                        Recht and Rodt
                              |
                    German pressure
                              v
                            Poteau
                              |
                              v
West bank  <===  Salm  <=== Vielsalm  <=== Commanster
    |                         |               |
  refuge                   engineers     twelve vehicles
```

The two roads converge at Vielsalm. The road layer connects Commanster directly to Vielsalm. Poteau covers a separate approach. Sending the trucks through Poteau would manufacture a detour and erase the player's decision.

1. **Commit the platoon.** Keep the three Shermans and Jeep as the recommendation. Push armor towards Poteau to gain time, or hold closer to Vielsalm and keep a mobile reserve for the rear of the convoy.
2. **Protect the crossing.** Release three packets of four vehicles. A controller holds the next packet while the deck is occupied. A truck under fire stops short of the entrance. A disabled truck can be towed clear by the engineers while the player covers them. Smoke can buy time for the recovery.
3. **Decide when to leave.** The player can call the rear guard back before the last packet. Enemy armor advances if the screening force breaks contact. Keep a live count of vehicles across, waiting, disabled and lost. The map highlights the last group still east of the river.
4. **Give the demolition order.** The engineers report when the charges are ready. Count vehicles only once they clear the far end of the deck. Require ten of twelve across and at least one player tank safe on the west bank. An occupied deck blocks detonation. Warn about anyone remaining on the east bank and let the player wait for them.
5. **See the result.** The bridge closes physically. The pursuers brake or seek another crossing. The report lists the rescued vehicles, the fate of the rear guard and the bridge. Saving all twelve earns an extra recovery opportunity in a later, connected operation.

Ten is the proposed hard minimum, matching the current survival requirement. Fail as soon as fewer than ten can possibly arrive. A route search failure never counts as a casualty. If the engineers are lost, a surviving crew can finish the job at the prepared demolition point.

### A crossing to fix before the pilot

At Vielsalm the town objective is at scenario coordinates (17490, 16490). The 8 m road intersects the Salm centerline around (17276, 16587), roughly 235 m away. The [current closure check](../src/sim/tiles.go) uses 180 m around the objective.

I checked the following points in the simulation. For each run I removed opposition, marked the first task complete, placed a tank on the second objective and let the normal demolition rule run for 1,800 ticks. All three checks ended in victory with zero bridge hit points.

| Mission and sampled road center | Distance to objective | Before demolition | After demolition |
|---|---:|---|---|
| A10 · Vielsalm (17276, 16587) | 235 m | Passable | Still passable |
| A05 · Stavelot (17858, 19322) | 153 m | Passable | Blocked |
| A05 · Stavelot (17764, 19255) | 176 m | Passable | Blocked |

These checks sample deck centers. A full route test must also cross both banks. Bind demolition, deck occupancy, route invalidation, visuals and scoring to the same verified crossing. At Stavelot, specify which of the two crossings the engineers should close. Increasing the radius would make it harder to distinguish nearby bridges.

## Three more operations to test the idea

### A08 — Who is entering Malmedy?

Use the two real M10s and five disguised Panthers already in the scenario. A friendly pair requests passage. A second formation appears through the mist. Friendly crews hold fire on uncertain contacts. The player can compare vehicles through binoculars, ask the checkpoint for confirmation or wait for a hostile act. Provide at least two independent ways to identify each suspect, including an option with a damaged radio.

The map, automatic gunners and target cycling must all respect uncertainty. Show that a challenge is pending. A confirmed enemy becomes a normal contact. Success means stopping the infiltrators before they pass the checkpoint. Bringing both friendly M10s through unharmed earns the best result. Never demand a blind guess or require a particular language to interpret a spoken clue.

### A14 — Lead Task Force Hogan out at night

The eight groups at Marcouray form a column on foot. The Jeep scouts and guides them. It cannot carry an entire garrison. The mapped roads offer a short route through Beffe, where a gun and patrols are already placed, and a longer route through Hotton. Verify the second route at infantry speed before setting its length or any deadline.

The column follows the last safe waypoint and halts under cover if the guide gets too far ahead. Show the tail and any stragglers. Let another Jeep take over at the column if the first is lost. An optional M3 can carry a wounded group. Six groups must physically reach Soy. Avoid a long empty return by permitting accelerated time while the route is quiet and slowing down on contact.

### A22 — Break contact at Noville

At first the player can see about 200 m. The existing fog curve opens toward 1,200 m between minutes three and twelve, subject to weather. Two M18s cover the village. Three groups of paratroopers withdraw by bounds. One M18 may have to stay behind to cover the last group. A report from Foy goes silent.

Commit a reserve to check the road for the two StuGs already at Foy, or keep it in Noville to cover the withdrawal. Waiting helps identify threats but exposes the column as the fog lifts. Require two infantry groups and two player vehicles to reach Foy, including one tank. Report the fate of both M18s. A successful withdrawal can end with enemy tanks still in Noville.

## Make the roads tell the story

| Situation | What the player sees or hears | What can change |
|---|---|---|
| Behind the line | A sentry stops a truck to let a recovery vehicle pass. Mechanics work beside a parked tank. | Traffic clears without a radio request. Camp scenery leaves parking and services untouched. |
| Approaching a cut road | Empty trucks and wounded crews head back. Loaded trucks wait under trees. A scout returns with an old contact report. | Reconnaissance can confirm the danger or reopen the route. A column left alone may take a detour. |
| In the woods | Engine noise carries beyond the visible tree line. Fresh tracks cross the road. Snow gradually softens the marks. | The tracks may belong to a friendly patrol. Only observation confirms the contact. No map marker follows hidden vehicles. |
| Inside the pocket | A field kitchen closes as a column departs. A gun crew conserves shells. A distant transport is heard during a clearing. | A supply delivery restores a specific battery or recovery crew. The player sees it resume work. |
| As the sky clears | A previously hidden column comes into view. Friendly fighters arrive only where weather and mission rules permit. | The player may spend a clear interval scouting or supporting an attack. Mandatory goals remain achievable in a blizzard. |

Most activity should pass without dialogue. A quiet stretch through fir trees makes a truck hurtling back down the road meaningful. Use actual vehicle sounds, light, tracks and outgoing fire. Keep radio priority for immediate threats, then changes to the main assignment, then optional calls. Expire stale requests. An ally should acknowledge assistance by doing something the player can see.

## Bastogne as a recurring place

Use the existing pocket outline for the relevant dates. Mark the status of a few named roads independently from territorial shading. Show the last confirmed passage, direction, time and reporting unit. A friendly village may have a cut supply road. A patrol can cross disputed ground without capturing it.

- **A23.** The column at Longvilly and the command post at Neffe need help at the same time. Rescuing either can save the operation. Getting four of eight vehicles out and evacuating the command post earns full success. The trucks provide supplies. The command post provides earlier warnings.
- **A24–A25.** Show the results when the dates permit. A rescued radio crew warns of a flank attack. Saved trucks replenish a battery. If the player starts directly here, issue the normal support allocation.
- **A26–A28.** The relief effort approaches from outside. Give engineers a real crossing at Martelange. Warnach and Bigonville lie on separate road links from Martelange. Let the player choose which branch to support first. Preserve Cobra King's five-minute dash in A28. Once the Jumbo arrives, show the first relief vehicles and ambulances moving in opposite directions during the victory scene.
- **A31.** Return to the road the player helped open. Interrupt an armored thrust before it cuts the working supply line. Trucks stop, reverse or continue according to what happens in the ambush.

Operations sometimes move backwards in time. Record results with their sector, effective date and expiry. Check dates against the **whole history** on each deployment. A25 takes place on 25 December, A26 begins on 22 December and A28 on 26 December. A25 can affect A28 without leaking into A26. Never take away the minimum force needed to win because of a previous result.

## Pacing across all 38 operations

The table gives each operation a main decision. Keep selected battles short. Introduce a new responsibility only when the player can see who benefits.

| ID | Proposed emphasis | What settles the action |
|---|---|---|
| A01 | Choose which gun crew at Höfen to cover. | Repel the assaults and keep the line intact. |
| A02 | Use the moving M10s as spotters. | Cover the withdrawal to Elsenborn. |
| A03 | Rotate the reserve between threatened approaches. | The defenders survive the final assault at Dom. |
| A04 | Decide when to disengage at Ligneuville. | The last friendly vehicle clears the road to Recht. |
| A05 | Split the force between the depot and engineers. | Eight fuel stocks survive and the intended bridge is down. |
| A06 | Choose the opening shot on the narrow station road. | Stop the leading armor before the station. |
| A07 | Exploit one of three converging Allied approaches. | Join a neighboring force inside La Gleize. |
| A08 | Identify disguised armor. | Stop infiltration at Malmedy. |
| A09 | Trade defensive positions for time. | The rear guard escapes towards Vielsalm. |
| A10 | Choose when to withdraw and demolish the crossing. | Ten convoy vehicles cross and the bridge closes. |
| A11 | Use the M21 to cover the withdrawal of gun crews. | The surviving crews clear the crossroads. |
| A12 | Break contact at night and regroup for daylight. | The regrouped force takes Manhay. |
| A13 | Use a Stuart to find the threatened approach. | Friendly traffic clears Hotton bridge. |
| A14 | Guide a column through the dark. | Six groups reach Soy. |
| A15 | Find the firing Wespe or isolate its observers. | The relief force enters Verdenne under cover. |
| A16 | Intercept the column before it reinforces Humain. | An allied force enters Humain while Havrenne holds. |
| A17 | Cut the supply route at Conneux or attack Celles early. | The pocket falls, with enemy mobility affected by delivered fuel. |
| A18 | Decide whether to follow the decoy Jeep. | Keep the Dinant crossing secure until relief arrives. |
| A19 | Screen an evacuation from Clervaux. | The evacuation party reaches Allerborn. |
| A20 | Choose which isolated garrison to supply first. | Deliver to both sites and see their defenses resume. |
| A21 | Fall back between roadblocks as the column passes. | The last friendly packet clears the road to Bastogne. |
| A22 | Withdraw before the fog lifts or wait for a clear shot. | The surviving force reaches Foy. |
| A23 | Divide help between Longvilly and Neffe. | Rescue the column, the command post or both. |
| A24 | Choose where to keep a reserve through the night. | Contain the second penetration at Marvie. |
| A25 | Send the Hellcats against a moving breakthrough. | Stop the spearhead short of Bastogne. |
| A26 | Protect bridge work and choose a branch to open. | A relief column passes Martelange and both branches reopen. |
| A27 | Anticipate the counterattack after entering Chaumont. | Keep an exit open for the assault force. |
| A28 | Commit the Jumbo to a fast breakthrough. | Reach Bastogne in five minutes and watch relief begin. |
| A29 | Draw the counterattack away from the crossing. | A second formation gets through to Eschdorf. |
| A30 | Relieve two isolated positions. | Both garrisons make contact and can withdraw or resupply. |
| A31 | Choose where to spring the ambush. | The Arlon–Bastogne supply road stays open. |
| A32 | Use the M24 to locate Tiger IIs and find a bypass. | The assault enters Wardin. Destroying both Tigers is optional. |
| A33 | Scout the road between the villages. | The main body reaches Mande-Saint-Étienne along the reported route. |
| A34 | Rotate support between British infantry positions in a blizzard. | The line survives the last counterattack at Bure. |
| A35 | Scan the forest road and recover a stranded vehicle. | The lead formation reaches the bridge at La Roche. |
| A36 | Establish radio contact and guide the other formation. | Two independent forces meet at Houffalize. |
| A37 | Choose a route through the defile and a staging point at Born. | The column enters Saint-Vith. |
| A38 | Decide when to close the bottleneck as the rear guard fights. | Stop the retreat at Dasburg. Count vehicles that escaped, surrendered or were destroyed. |

## Preparation, travel and campaign boundaries

Keep the existing choice of starting operation. At each new assignment show the proposed roster, its size limits, the other units' plans and any required equipment. Preserve specialist requirements such as Cobra King, the radio Jeep and the minimum surviving tank strength. The host confirms the roster. Show provisional observers before deployment. Keep camp capture, service and replacement behavior identical across visual themes.

Offer an optional drive when the same formation follows a verified route forward in time. A shift to another sector, army or earlier date opens the next preparation screen directly. Explain the change on the map. Carry crew experience within a continuing formation. Retain the previous roster in reserve when the player takes over a different command. Keep new operations playable directly from the mission selector.

## Delivery and tests

1. **A10 and ordinary road traffic.** Separate reusable movement, suppression, recovery and cargo handling from the Normandy-specific conditions in [detachments.go](../src/sim/detachments.go). Use the active atlas, winter placement and speed rules. Add a bridge queue and a verified exit on the west bank. Test a stalled lead truck, a blocked exit, a manual withdrawal and a reload with vehicles on both banks.
2. **A22, A14 and A08.** Test withdrawal under changing visibility, the guide getting lost and a damaged radio. Check that no automatic targeting or map label gives away a disguised vehicle. A co-op player watching the column from a different road must see the same vehicles and casualties.
3. **Bastogne and preparation.** Track only confirmed local outcomes. Keep independent activity outside mission kill totals. Support legacy winter saves through their current operation. Test direct entry, reverse dates, replay and the December–January boundary. Keep mission IDs and saves language-independent. Localize orders, warnings, reports and current controls in English and French.
4. **Extend selectively.** Validate each route with the largest legal formation. Simulate movement in detail around every driver and any active firefight. Bound the number of unrelated encounters. Compare a run where the player watches, one where they intervene and one where they leave. Check that the outcome persists and that a failed optional event never blocks the main mission.

**First playtest.** If the player parks at Vielsalm and turns off the objective panel, can they tell who is retreating, where the danger is coming from and when it is time to pull back?

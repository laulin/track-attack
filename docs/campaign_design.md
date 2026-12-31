# Campaign design for Track Attack

**Design guide for future campaigns and revisions of existing campaigns.** The [player manual](manual.md#between-campaign-missions) describes the Normandy implementation and the [mission list](manual.md#normandy-field-missions) explains how to play each revised assignment.

A player who stops at a crossroads should be able to watch a battle develop, understand who needs help and decide whether to intervene. A player who finishes an operation should know why the next assignment calls for a different platoon.

- [Moving between operations](#moving-between-operations)
- [Choosing a platoon](#choosing-a-platoon)
- [Camp appearance and services](#camp-appearance-and-services)
- [Territorial control on the map](#territorial-control-on-the-map)
- [Activity across the battlefield](#activity-across-the-battlefield)
- [Missions built around other units](#missions-built-around-other-units)
- [Writing and testing a campaign](#writing-and-testing-a-campaign)

## Moving between operations

**Make preparation at camp part of every new assignment. Keep the drive optional.** Give the player one place to read orders, choose vehicles and deploy. A player who likes the proposed platoon can start with one confirmation.

### The route through camp

1. **Finish the operation.** Keep the option to pursue secondary objectives, use field service or read the report. Preview the next assignment, its camp, the distance and the recommended vehicles before choosing a route.
2. **Travel to the next camp.** Show the camp and proposed route over the [territorial control map](#territorial-control-on-the-map). Drive there with the outgoing platoon in its current condition, or take fast travel. A driver can switch to fast travel partway through. Losses, supplies consumed and encounters already resolved remain in the record. Fast travel skips the remaining road events.
3. **Arrive at the assembly point.** Place a signed entrance on a friendly approach to the camp. During manual travel, any player driving a platoon vehicle can reach it for the group. Fast travel opens the same preparation screen at that camp. Record the outgoing platoon's final condition once.
4. **Read the orders and choose the new platoon.** Show the assignment, friendly plan, victory and defeat conditions, available vehicles and any essential roles together. Start with the recommended formation selected. Players can customize it or deploy immediately.
5. **Deploy.** Save the confirmed roster and start the operation clock. For an ordinary ground mission, give the player control of the new column at the camp exit. The road ahead is the opening of the mission. For a landing, airborne insertion or distant starting line, cut directly from preparation to the authored opening. Avoid a second compulsory transfer.

The camp must lie on a sensible approach to the action. Test the drive from the previous operation and the route out with the largest permitted formation. When the campaign changes theater or jumps in time, take the player straight to preparation at the new camp. Offer manual travel wherever the map supports a coherent route.

### Arrival must always be possible

The assembly point belongs to the transition. Place it outside the camp capture circle. Arriving there never captures a camp, opens its services, removes nearby enemies or advances an objective. Likewise, visiting a camp during a battle cannot start another mission.

- Choose a safe fallback assembly point if the approach is blocked, locked, cut off or under attack. Show the change before rerouting the player. Keep fast travel available.
- If the last vehicle is lost after victory, record the loss and offer immediate transfer to preparation. The completed operation stays won.
- Start a new campaign at its first preparation screen. After the final victory, go to the campaign report.
- Start a replay from the confirmed deployment, with the existing restart options. Let the player return to preparation explicitly to try a different formation. Replaying a battle must never repeat the preceding drive or award its results twice.

## Choosing a platoon

The campaign provides a fresh set of vehicles for each assignment. **Crew experience follows the crews. Vehicle condition follows the outgoing vehicles until handover.** This gives a reconnaissance patrol, a relief column and an assault force different starting strengths without asking players to rebuild their platoon from scratch.

### What the mission author supplies

| Decision | Authoring rule |
|---|---|
| Recommended formation | Supply a balanced, playable roster in numbered order. Explain the job of each specialist. |
| Size | Set minimum, recommended and maximum vehicle counts. Leave room under the engine's nine numbered slots for any reinforcements that join the player. Independent allies use no player slots. |
| Available vehicles | Offer a selection appropriate to the unit, sector and date. Show quantities where availability is limited. The selection comes from the operation and is independent of camp scenery. |
| Essential capabilities | Require only what the victory rules actually need. Express alternatives where possible. Specify an exact model only when its equipment or identity matters. |
| Optional opportunities | Flag secondary tasks that a selection makes harder or impossible. Allow deployment if the primary mission remains viable. |
| Starting positions | Provide clear parking and exit routes for every legal size. Check specialist positions, landing craft and any vehicles that must arrive later. |

### What the player controls

Show the vehicle count and allowed range beside the numbered roster. Let players add, remove, swap and reorder vehicles, assign experienced crews and choose their starting vehicle. Keep an option to restore the recommendation. Reusing the previous layout should copy eligible choices into the draft and flag conflicts for review.

Explain the consequence of each invalid choice beside the affected row. If the last transport is removed from an evacuation, show how much lift is missing and offer a suitable replacement. Avoid silent substitutions. Validate the entire roster again on deployment.

Give smaller formations a practical use. A short reconnaissance column is easier to conceal and turn around on a narrow road. Extra transports reduce the number of journeys but need more protection. Keep enemy strength tied to the scenario and chosen difficulty so the player can judge these trade-offs.

### Worked example — relief of an isolated company

Three groups need transport. Two must reach safety. The third is optional. Each empty carrier takes one group per trip. Return trips are possible and the company can hold long enough for a second run.

| Formation | Vehicles | Player's decision |
|---|---|---|
| Minimum, 2 | 1 transport, 1 escort | Make at least two trips and decide who moves first. |
| Recommended, 4 | 2 transports, 1 tank, 1 scout | Find a safe route and bring out two groups together. |
| Maximum, 6 | 3 transports, 2 tanks, 1 scout | Attempt a single evacuation of all three groups while protecting a longer column. |

Require one transport and one escort. A tank or an armored car can escort. Provide empty carriers at departure and show free seats, embarked groups and survivors delivered. A vehicle reaching the destination empty earns no credit. If a carrier is lost, recalculate whether another trip can still save the required groups.

### What carries over

| Across the handover | Proposed treatment |
|---|---|
| Crews | Keep experience by crew identity. Preserve familiar numbers where possible. Place unused crews in reserve when the player downsizes. Fill new positions with available reserves, then standard crews. A crew can occupy only one vehicle. |
| Vehicles | Return the outgoing vehicles at camp. Issue serviceable vehicles with the mission's stated starting supplies. Record earlier damage, expenditure and losses in the report. A change of vehicle model during an operation still follows the existing camp rules. |
| Campaign history | Keep results, captured camps, relevant wrecks and damage, and consequences of earlier actions. Apply local effects only where the sector and date make sense. |
| Orders and passengers | Clear old routes, targets and temporary attachments. Resolve transported groups before handover. Carry a group into another operation only when the author has linked the two assignments. |

Fresh issue reduces the long-term cost of vehicle damage. Keep mechanical trouble meaningful during combat and manual travel. Let successful relief or supply work improve the next local operation, for example by making an extra escort available. Guarantee a viable recommended roster even after severe losses.

For several engagements that should share damage, ammunition and vehicles, make them **phases of one operation**. A night attack followed by a dawn counterattack is a good candidate. Explain the length of the commitment at preparation.

## Camp appearance and services

**All camp types retain the same player functions.** A workshop can show mechanics and a disabled tank. A medical camp can show ambulances and stretcher parties. A supply camp can show stacked crates and loading trucks. A headquarters can show antennas, staff cars and dispatch riders. Infantry and artillery camps can show resting troops or gun crews.

Keep the familiar tent marker, flag, parking area and access roads. Leave enough space for the full platoon to park, turn and leave. Route passing traffic around parked vehicles. Decorative troops and vehicles cannot capture, contest or obstruct the camp.

Preserve the [existing camp interaction](normandie_campaign/campaign.md#army-camps) in the field.

- Respect unlock conditions, contested areas, supply interruptions and previously captured sites.
- Capture an available camp by parking one platoon vehicle within 50 m for five uninterrupted seconds with no qualifying enemy within 70 m.
- Keep a vehicle parked at an open camp to manage the squad. Change parked vehicles or replace losses in existing numbered slots. Preserve crew experience, other deployed vehicles and their orders.
- Continue to use the recovery half-track for field repairs and resupply. Camp appearance grants no exclusive equipment, bonuses, penalties or extra services.

Platoon size changes only during preparation between operations. The preparation screen is separate from the field camp editor. A player who visits a medical camp and a workshop during the same battle should find identical options under identical conditions.

## Territorial control on the map

Show who holds the ground on the briefing, travel and tactical maps. A player planning a drive should be able to trace a longer route through friendly country or choose a shortcut across disputed ground. Show the effective date of the control map and keep the front line visible at theater scale.

| Reported control | Map treatment |
|---|---|
| American | Translucent blue area with a US sector label |
| Other Allied forces | Blue area labeled with the holding force where known. Use a general Allied label for mixed or unidentified sectors. |
| German | Translucent red area with a German sector label |
| Contested | Ochre diagonal hatching across the disputed ground |
| Unknown | Unshaded terrain identified in the legend |

Use the campaign's own force names in other theaters. Give adjacent Allied sectors a thin dividing line when their boundaries are known. Provide a legend and a visibility toggle. Draw the shading beneath roads, rivers, labels, camps, objectives and contacts. Fade it at close zoom and keep open water clear. Labels and patterns must remain readable without relying on color alone.

### How control changes

- **At deployment**, use the latest applicable map for the operation's date or phase. Supply separate land polygons for beachheads, pockets and isolated positions. A front line alone may leave the holding force on either side ambiguous. Leave unsupported areas unknown. For example, Normandy's first dated front is 12 June. Earlier landings need their own beachhead data.
- **During play**, update the affected area when a confirmed report establishes that a force has secured, disputed or lost a designated sector. A passing scout, a single ambush or the capture of a camp cannot transfer control of the surrounding countryside. A town can change hands while its approaches remain contested.
- **Between operations**, retain confirmed changes during the drive. At the next briefing, apply the new dated map and carry forward only local outcomes that still apply. Keep future gains hidden when operations move backward in time.

Use the same control data for town markers, route planning and local activity. Friendly territory can still contain hostile patrols. Shading must never disclose unspotted units, reveal ambushes or change the rules for using a camp.

## Activity across the battlefield

### Give traffic a purpose

Use the dated front, friendly positions, road network and current operation to place activity. Where a campaign has no front line for a given date, let the author mark friendly approaches and contested routes.

| Area | Activity a player might observe | Possible intervention |
|---|---|---|
| Rear area | A convoy leaves a depot, a damaged tank waits for recovery, infantry rest in an orchard. | Pass through or accompany the convoy. |
| Approach to the front | Scouts return, an artillery battery fires, a column turns off the road to let traffic through. | Receive a contact report or help a stalled column. |
| Contested ground | Infantry exchange fire across a lane, a gun changes position, a rear guard withdraws. | Support the attack, cover the withdrawal or bypass the fight. |

Mix quiet stretches, ordinary military traffic and occasional calls for help. Most passing units should require no input. Avoid a radio request at every junction. Use activity during missions as well as manual transfers so players who prefer fast travel still encounter a working army.

Each active group needs an origin, a destination, a task and a response to danger. Give opposing forces reasons to move, report, reinforce, surrender or disengage. A group can finish its task while the player watches. A retreating patrol that gets away may warn a nearby position.

### Make cooperation visible

Independent allies follow their own plan. The player commands the numbered platoon. Show the allied route, current intention and last reported obstacle on the map when communication permits. Keep indirect fire, smoke, armored support and transport under the player's existing controls.

For an infantry assault, give the section a sequence of covered positions. Under effective fire it takes cover, identifies the threat and requests help if it cannot advance. Reassess after suppression, smoke, destruction of the threat or the opening of a safer route. When the crossing becomes possible, the section moves and reports its progress. If blocked by terrain, retry another route and expose the reason for the delay.

A pinned section should survive long enough for a player who has just received the call to respond. Keep optional encounters independent of primary victory. An essential friendly force needs an explicit fallback or a clear defeat condition if it can no longer succeed.

### Follow one encounter to its conclusion

A convoy rounds a bend while rifle teams exchange fire across a field. The lead truck stops behind a hedge. A scout reports a machine gun covering the road. The player can watch the escort work around the hedge, lay smoke across the gun's sight line or drive on.

If the crossing clears, the trucks resume their journey. If it stays blocked, the convoy turns back and reports the road closed. On returning, the player should find the outcome of that encounter. A delivered load might provide extra ammunition for a nearby allied battery. Passing the convoy again cannot trigger a second delivery.

Use local sound, visible tracers, smoke and radio reports from the same encounter. Distinguish routine traffic, tactical warnings and requests for help. Cancel obsolete requests and acknowledge outcomes. Preserve quiet intervals and give urgent platoon warnings priority.

### Keep the simulation affordable

Simulate movement, observation, combat and damage in detail near players. At intermediate distances, update groups and visible activity less often. Far away, track routes, progress and outcomes. Tune distances on supported hardware using binoculars, long-range fire and separated co-op players.

Keep a group in detail while any player can observe or engage it. Preserve identity, location, losses, cargo and task when changing detail levels. Avoid visible appearances, duplicate casualties and sudden outcomes during a firefight. Bound the number of active encounters and test traffic at narrow bridges and camp exits.

## Missions built around other units

Choose the result that matters to another unit, then decide how the player can influence it. Use the same result for the briefing, map, victory check and report. Capture and defense remain useful, especially between more demanding support assignments.

| Assignment | Decision for the player | Evidence of success |
|---|---|---|
| Armored infantry support | Suppress a gun, breach a hedge or flank a strongpoint. | Enough friendly infantry occupy the destination. A tank can stay outside. |
| Pickup and evacuation | Choose pickup order, escort and number of trips. | Named groups board, survive the journey and disembark in safety. |
| Mortar support | Shift between explosive rounds, smoke and a ceasefire as friendly troops advance. | The assault force crosses exposed ground and takes its objective within the loss limit. |
| Air defense | Position guns, track approaching aircraft and time reloads between passes. | The protected bridge remains usable and the required traffic crosses. Driving into a circle provides no protection by itself. |
| Convoy escort | Scout ahead, guard the rear or recover a stranded truck. | The required cargo reaches the receiving unit. |
| Reconnaissance | Observe and report contacts, choose a route home and avoid unnecessary fighting. | The command post receives verified sightings and the patrol returns. |
| Crew rescue | Locate survivors and choose between immediate rescue and covering a recovery team. | The rescued crew reaches safety. Recovering the vehicle can be optional. |
| Delaying action | Decide when to leave successive positions. | Friendly units escape and enough of the rear guard withdraws. |
| Route clearance | Open gaps and keep the route safe for following vehicles. | The designated column physically traverses the route. |
| Relief and resupply | Choose a route and protect unloading under fire. | The isolated force receives supplies and resumes fighting. |
| Counter-battery search | Locate guns from reports and firing activity before they move. | Fire on the protected unit stops and the guns can no longer resume it. |
| Coordinated offensive | Exploit a breakthrough or assist a stalled flank. | Friendly formations link up or complete complementary tasks. |

Vary consecutive missions by the player's main decision, who takes the initiative, the vehicle used and the risk of waiting. Read the sequence without place names. If several consecutive entries still read as driving to a marker and clearing it, change how at least one operation is won.

## Writing and testing a campaign

### Operation planning sheet

Copy this table for each operation. Campaigns supply their own places, formations and dates. Keep the underlying rules reusable.

| Field | What the author should specify |
|---|---|
| Identity and context | Stable campaign, operation and phase IDs, date, sector, front and links to previous outcomes |
| Territorial control | Dated sector boundaries, holding forces, disputed areas and confirmed events that change control |
| Arrival | Camp ID, entrance, fallback, supported travel choices, deployment positions and route to first contact |
| Platoon | Minimum, recommended and maximum size, default roster, alternatives, equipment limits, reserves and reinforcement slots |
| Friendly plan | Independent groups, routes, cover, timetable, requests, reactions to losses and fallback behavior |
| Opposition | Intent, initial activity, reaction to contact, withdrawal options and reinforcement triggers |
| Player decisions | At least two viable approaches where practical, plus the cost of waiting or disengaging |
| Resolution | Observable victory, defeat and optional conditions, report counters and effects on later operations |
| Local activity | Quiet areas, passing traffic, possible clashes, radio priorities and outcomes if ignored |
| Continuity | What persists through phases, what ends at camp and what a save must restore |

### Delivery order

1. **Build the camp transition and one infantry assault.** Test both travel choices, variable platoon size and an allied section that can finish its assault while the player covers it from outside the objective.
2. **Reuse those behaviors on the road.** Show territorial control on the maps. Add passing traffic, one independent clash and an optional request. Let players watch, intervene or drive on. Check the consequences on return.
3. **Add specialist operations.** Extend transport to independent groups, coordinate indirect fire with advancing allies and model hostile aircraft that can be hit or driven off. Introduce each capability through a mission that needs it.
4. **Expand the campaign.** Vary the sequence, add camp scenery and local consequences, then tune traffic density, radio frequency and performance across the full route.

The Normandy examples are M20 for armored support, M11 for parachutist transport, M08 for mortar support and M41 for air defense. Keep the [Ardennes](ardennes_campaign/campaign.md) progression rules separate.

### Acceptance checks

- **Preparation.** Drive and fast travel to the same camp. Confirm both paths offer the same mission roster for equivalent campaign outcomes. Test a blocked entrance, a mid-drive switch, a lost final vehicle and an opening with no preceding drive.
- **Roster.** Complete a mission with its minimum and recommended formations. Deploy the maximum, including scheduled reinforcements. Downsize and expand again without duplicating crews or erasing their experience. Show a clear correction for an invalid draft.
- **Camp parity.** Compare every visual theme under the same conditions. Verify capture, interruption, access, replacements, parking, recovery and supply cutoffs. Confirm that preparation does not change camp ownership.
- **Map control.** Check separate beachheads, an encircled pocket and a route crossing disputed ground. Verify that a confirmed change updates the sector and its town markers for all players and survives a reload. Check the legend, toggle and readability at both zoom extremes.
- **Independent action.** Stop and watch an encounter progress. Repeat with assistance and verify that the outcome can change. In the infantry pilot, parking a tank on the objective alone must never win the battle.
- **Continuity.** Save and resume during a drive, in preparation and after deployment. Restore the draft, passengers, independent groups and completed events exactly once. Existing saves must resume their current operation without a forced roster change. Introduce preparation at the next handover.
- **Co-op.** The host confirms travel and deployment. Everyone sees the draft and the same confirmed roster. Keep field camp permissions unchanged. If fewer vehicles than drivers are chosen, show who will observe before confirmation. Test reconnection and players observing the same event from different distances.
- **Content and language.** Keep original source material byte for byte. Supply gameplay changes separately. Use stable IDs in saves and network messages. Localize orders, radio calls, roster explanations, errors and reports at display time in English and French, with English fallback. Preserve placeholders and show each player's current key bindings.

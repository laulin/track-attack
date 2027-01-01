# Track Attack player manual

[Getting started](#getting-started) · [First mission](#your-first-mission) · [Training](#training-exercises) · [Game modes](#game-modes) · [LAN co-op](#lan-co-op) · [Controls](#default-controls) · [Command wheel](#command-wheel) · [Combat](#spotting-and-combat) · [Objectives](#reading-your-orders) · [Repairs](#repairs-and-replacements) · [Saves](#saving-and-resuming)

## Getting started

Download the archive for your computer from [Releases](https://github.com/laulin/track-attack/releases) and extract it. The game uses a keyboard and mouse.

| Platform | How to start |
|---|---|
| Windows x64 | Double-click `track-attack-windows-amd64.exe`. |
| Linux x86-64 | In the extracted folder, open a terminal and run `./track-attack`. |
| Raspberry Pi 64-bit | In the extracted folder, open a terminal and run `./track-attack-linux-arm64`. |

Windows and Linux x86-64 require OpenGL 3.3. On Raspberry Pi, use a 64-bit Raspberry Pi OS desktop with OpenGL ES 3.0 or later. Both Linux builds require Wayland or X11 and `libffi.so.8` (package `libffi8` on Raspberry Pi OS).

If you have the source code, follow the [build instructions](#building-from-source).

Choose **Settings → Language** to switch between English (the default) and French. The change takes effect immediately and is saved in your profile. Each LAN player can choose their own language.

In **Settings**, click the left or right arrow to change the display mode, window size, master volume or music volume. You can also use the **Left** and **Right** keys or scroll over a setting. Add `-silent` to the launch command to disable audio.

Choose **Settings → Color filter** from the main menu or during a battle. **Front** is the default, with muted greens and fine film grain. **Ash** gives the scene cooler shadows and stronger grain. **Iron** adds warmer highlights and deeper contrast. Choose **Original** to turn the filter off. Your profile remembers the choice. The tactical map, instruments and reticles stay clear.

**Change the controls.** Choose a category in **Settings**, click an action and press a key. Only **Esc** is reserved. If another action uses that key in the same view, review the proposed changes and click **Apply changes** or press **Esc** to cancel. Right-click a binding to clear it. Clearing **Fire** restores left-click. **Reset controls** restores all categories.

## LAN co-op

Up to four people can share one platoon in a campaign, standalone mission or skirmish in either theater. Training is always solo. Use the same game version on a trusted LAN or VPN.

1. **Pick a name.** Open **Settings**, click **Name**, type up to 16 characters and press **Enter**. The game generates a nickname if you leave the default in place.
2. **Host a battle.** Start or resume a game as usual. From the vehicle view, press **Esc** and share the six-character code at the top with your guests. **The battle keeps running**, even before the first guest joins. For private solo play with pause, turn off **Host LAN games** in the main menu's settings before deployment.
3. **Join a battle.** Choose **Play → Join LAN game**, click **Join** next to the host’s name and enter the code. If the list stays empty, use **Direct Connect**.
4. **Check the roster.** Press **F1** for names, player colors, vehicle numbers and round-trip time to the host in milliseconds. Use **F1** or **Esc** to close the panel. **Kick** disconnects a guest. **Ban** also blocks that network address until the host ends the session.

### Direct Connect

- **Host** — Press **Esc**. Use **Next address** to select the interface your friends can reach, such as your VPN adapter. Click **Copy invitation** and share the invitation privately. It contains the address, UDP port and join code.
- **Guest** — Choose **Play → Join LAN game → Direct Connect**. Click **Paste invitation** or press **Ctrl + V**, check the address and click **Connect**. You can also type an IPv4 address or hostname, press **Tab** and enter the code. Include the port for a custom address such as `10.8.0.12:41000`.
- **Network** — The game uses QUIC over UDP port **39742** by default. Change it in **Settings → UDP port** before hosting. Allow incoming traffic on that UDP port from your friends. Direct Connect works without the IPv4 broadcasts used for discovery on UDP port **39741**. Guests still need a route to the host. A VPN that isolates clients or a NAT that blocks incoming traffic can prevent a connection.

### Sharing the platoon

Each player has a distinct color. Look for a matching pennant on their vehicle’s antenna. Aim at the vehicle to see the player’s name below its type and range. The color follows the player when they switch vehicles.

Each player can share one navigation marker. On the tactical map, press **P** or **Alt + left-click** to place or move yours. **Delete** clears only your marker. Everyone sees the markers in their owners’ colors on the map and compass. Hover over a marker to see who placed it and how far away it is. The compass shows the distance to your own marker.

Guests take the first available vehicle in roster order. Each driver controls movement, sights, ammunition and weapons. Press a vehicle number to switch to a free seat. If your vehicle is destroyed, you take a free one. If all surviving vehicles have drivers, you become an observer, even if you are the host. Use **Left / Right** to cycle through third-person views. You return to driving automatically when a vehicle becomes available.

Every driver can use the [tactical map](#on-the-tactical-map) and [command wheel](#command-wheel) to command their own vehicle and crews without a human driver. **F** sends that formation to the pointer. Orders leave other players' vehicles under their control. Your numbered groups and marker are personal. In skirmishes, click an available objective to set the platoon's shared priority.

**Support is shared.** Select an observer, choose a battery or aircraft weapon on the map and click the target. You can also call the 75 mm gun from the wheel. The first accepted call reserves the fire mission until the last impact. Everyone sees the target, ammunition and reload times. Each battery reloads separately. All aircraft weapons share one plane, so **Recall** sends it back to base for everyone.

The platoon has one M3 recovery half-track. The wheel calls it to your vehicle. On the map, **Call recovery** sends it to the selected crew. Click the blue cross to gather vehicles for service.

Camps have the same prerequisites as in solo play. Once a camp unlocks, park within 50 m for five seconds and keep enemies more than 70 m away. Anyone, including an observer, can use **Tab → Camps → Manage squad** to change parked vehicles and replace losses. Drivers keep their numbered slots. Coordinate changes with your teammates before confirming.

Time runs at **×1** with guests connected. The host chooses when to restart, open the mission report or start campaign travel. During manual travel, any driver can reach the rendezvous for the team. Guests stay connected through reports and deployment into the next operation.

Only the host saves the battle and campaign progress. Guests can leave through **Esc → Leave game**. Ending the session disconnects everyone. Resuming a save creates a new code. Share it privately and use a trusted network. The game authenticates each QUIC connection with a challenge and response protected by TLS 1.3. The game never transmits the code itself.

## Your first mission

Choose **Play → Training → The church depot**. Set the difficulty to **Recruit** for a gentler first battle, then select **Deploy platoon**. Your goal is to get **one vehicle** to the red objective in Vire, north of the river.

1. **Scout from the Jeep.** Press **3**, then **B** for binoculars. Look up the road toward the bridge. Scroll to zoom. Press **B** again to return to the driver's seat.
2. **Send the first Sherman across.** Open the map with **Tab**. Left-click the first Sherman’s pin, then right-click the road just beyond the north end of the bridge. Watch its marker move. The map leaves the battle running.
3. **Cover it with the second Sherman.** Close the map with **Tab** and press **2**. Right-click to enter the gun sight. Use the wheel to zoom and the mouse to turn the turret. Center the crosshair on the target, check that your first tank is clear, then left-click to fire.
4. **Reach Vire.** Press **Z** to drive forward and **S** to reverse. Steer with **Q** and **D**. Cross the bridge and follow the main road north or turn west at the crossroads to flank the defenders. When a vehicle reaches the objective, the mission report opens.

![Training map showing two Shermans and a Jeep south of the bridge and a formation preview on the road to Vire](images/church-depot.jpg)

*The two Shermans belong to group 1. The green arrow shows their final heading. Select the Jeep in slot 3 to see its longer spotting range.*

## Training exercises

Choose any exercise under **Play → Training**. Check the upper left of the vehicle view or the line below the support controls on the tactical map for the next step. Click an order in the map list to center its numbered marker.

| Exercise | What to practice |
|---|---|
| **01 · The church depot** | Stop the Sherman, right-click to enter the gun sight and zoom with the wheel. Use AP against the Panzer II. Wait for the reload before firing again. Get one vehicle to Vire. |
| **02 · The convoy route** | Lead each moving truck. The coaxial gun can damage trucks. Switch to the main gun for the Panzer IV escort. |
| **03 · The last square** | Take the square and destroy the Tiger in either order. Scout both crossings with Jeep 3. Use smoke to break the Tiger's line of sight while a Sherman moves to its flank. |
| **04 · Machine gun bursts** | Press **V** in the M16. Hold right-click to aim. Fire a short burst near the infantry and look for **Suppressed**. Fire directly into the truck on the right. |
| **05 · Jeep reconnaissance** | Drive Jeep 1 into circle 1 and stop. Press **B**, zoom and center the truck north of the bridge until it is identified. Return to Sherman 2 and keep both vehicles still within 15 m for 20 seconds. |
| **06 · Indirect fire** | Open the map with **Tab**. Select the M21 and use **B + left-click** on the gun at 1. Wait for the HE impact. Hold **B**, press **F** to select smoke and left-click bridge 2. |
| **07 · Artillery observer** | Select the Jeep on the map. Click **105 mm** and aim at the center of the gun line at 1. After the last impact, use **155 mm** for the tank at 2. |
| **08 · Air support** | On the map, use **12.7 mm** across the truck line at 1. Wait 20 seconds for the turn, then drop the **500 kg** bomb at 2. If you miss, **Recall** restores the load in three minutes. |
| **09 · Under bombardment** | Hold the north bank for 20 seconds. Try calling **155 mm** fire with Jeep 3 on optional battery 2 first. Destroying both guns stops the shelling. Leaving the circle resets the timer. |

### Recognizing the threat

On **Standard**, the Panzer IV has 110 HP and its 75 mm gun deals 31 damage per hit. The Tiger has **190 HP** and its 88 mm gun deals **52 damage**. Three hits can destroy a fresh Sherman. In clear open terrain the Tiger can spot a tank at **675 m** on Standard and **891 m** on Veteran.

**Inspecting armor.** In the Encyclopedia, click **Armor zones** or press **A**. Green marks the thinnest plate on this vehicle and red the thickest. The ring shows the hull plate facing a shooter at ground level. Select **Front**, **Side**, **Rear** or **Roof** for a straight view. An open fighting compartment has no overhead protection.

The table gives nominal thickness in millimeters and slope measured from vertical. Drag the model to see **Effective armor**, the distance a shell would travel through the plate at that angle. Each zone represents a single plate across the hull and turret. Values are rounded for gameplay. References include the [early Sherman specifications](https://www.theshermantank.com/wp-content/uploads/M4-Early-spec-sheet.pdf) and [Panzerworld’s Panther tables](https://panzerworld.com/pz-kpfw-panther).

Compare effective armor with the firing vehicle’s **AP penetration**. An AP round deals full damage up to its rating and half damage up to 125% of that rating. Thicker armor stops it. Grazing hits can ricochet. For example, a Sherman’s 75 mm gun has a 90 mm rating. A level shot square to a Tiger I faces about 101 mm at the front and 80 mm at the side.

Machine guns can pin exposed field gun crews, but crews behind concrete or tank armor stay protected.

## Game modes

| Menu | What to expect |
|---|---|
| **Play → Training** | Pick one of [nine exercises](#training-exercises) on fixed 5 × 5 km fields. Exercises 04–06 use only the assigned vehicles, without off-map fire support. |
| **New campaign → Normandy** | Choose one of five beaches. All lead to M06. Complete M06–M44 to liberate Rouen and unlock M45 at Le Havre. Deploying here replaces the Normandy save. |
| **New campaign → Ardennes** | Start at any of [38 winter operations](ardennes_campaign/campaign.md). Prepare two to nine vehicles at camp. Use A32, slot 4 for the M24 Chaffee. Opening preparation replaces the Ardennes save. |
| **Play → Missions** | Choose **Normandy** or **Ardennes**, select a mission and open **View mission orders**. The map shows your starting position and first objective. In Normandy, use **Start** to pick a checkpoint or **At contact**. Click **Continue through** or press **Tab** to play through the last mission shown. |
| **Play → Skirmish** | Choose **Normandy** or **Ardennes** and build a platoon of one to six vehicles. Set the weather, start time, support, time limit and number of objectives. Press **R** for a new 5 × 5 km map or **Enter** to deploy. |
| **Encyclopedia** | Inspect vehicles in 3D. Press **1** for Normandy, **2** for the Ardennes or **3** for all vehicles. Use left and right to switch sides and up and down to select a vehicle. Use **Page Up** and **Page Down** for longer lists. Press **A** to toggle armor zones. |

Ardennes skirmishes use generated winter terrain. Choose clear skies, snow, fog or a blizzard. The default platoon includes an M24 Chaffee in slot 3. Naval fire is available only in Normandy.

In **Breakthrough**, secure the crossing for 15 seconds, destroy the designated targets and hold the final position for 90 seconds. In **Raid**, destroy the targets in any order, then reach extraction. In **Mobile defense**, hold each site for 90 seconds. Read the field notes before choosing where to go first. Securing a crossroads can cut off enemy reserves.

![Approaching Sword Beach in campaign mode](images/sword-beach.jpg)

## Default controls

The tables show the default keys. Only the assigned key activates each action. For example, to drive with the arrows, assign them under **Settings → Vehicle**. The map has separate controls, so changing **Reverse** leaves **Stop selection** unchanged. **Shift**, **Ctrl** and **Alt** refer to the left-hand keys by default.

### In a vehicle

| Key or button | Action |
|---|---|
| **Z / S** and **Q / D** | Drive forward or reverse and steer left or right. |
| **1–9** | Take control of a numbered vehicle in your platoon. |
| **Mouse**, **wheel**, **C** | Aim or look around, zoom the optics, and center the view. |
| **B** | Raise or lower binoculars. |
| **V** | Switch between the tank interior and the roof. Jeeps and half-tracks stop when you leave the wheel to man the weapon. |
| **A / E** | Turn the tank turret left or right from the roof. |
| **Left-click** | Fire the selected weapon. |
| **M** | Deploy or pick up the M3 rifle team. In A14, carry one group from the column. |
| **H** | Issue a winter mission order in the vehicle or on the map. Challenge the column in A08, recall the rear guard in A10 or order demolition in A05 and A10. |
| **Right-click** | Switch between the tank driver and gunner. At a roof or mounted machine gun, hold to aim. |
| **R** | Reload the machine gun belt. |
| **F** | Cycle through AP, HE, smoke (SMK) and the coaxial gun (COAX) where fitted. The M8 Scott, M21 and AVRE use only HE for direct cannon or mortar fire. |
| **G** | Toggle the Sherman Crab's mine flail. |
| **Hold W** | Open the [command wheel](#command-wheel). |

### Driving and passing

On a dry, straight road, the Willys MB can reach **100 km/h**, the Armored car **89 km/h**, the M3 transport **72 km/h** and the M4 Sherman **48 km/h**. Rain slows vehicles immediately. Wet fields remain slow until the ground dries. Forests, hills, hedgerow country and marshes slow you further.

Crews under move orders choose their own pace. On a clear straight stretch, a faster crew can pass a slower column. The other drivers can move aside to share the road. Crews keep their assigned places at the destination. A **Follow me** order keeps vehicles behind the leader.

Enemy crews have more trouble hitting a fast vehicle, especially one crossing their line of fire. Your own gun is also less accurate on the move.

### On the tactical map

Press **Tab** to open or close the map. **Tab** returns to the vehicle you were driving. **Enter** puts you in the selected vehicle.

The watch beside your orders shows local time. In skirmishes, one second at normal speed advances the watch by one minute. A full day takes 24 minutes. Objective timers and reloads still count seconds of play. Campaign missions follow their own schedules.

| Key or button | Action |
|---|---|
| **Left-click** | Select one friendly vehicle. Click empty ground to clear the selection. |
| **Shift + left-click** | Add or remove a vehicle. The last selected crew observes for support. |
| **Left-drag** | Start on empty ground to box-select friendly vehicles. **Ctrl + A** selects the whole platoon. |
| **Double-click** | Select all friendly vehicles of that type visible on the map. |
| **Ctrl + 1–9** | Replace the group with the selected vehicles. Each vehicle leaves its previous group. The number beside its pin shows its new group. |
| **1–9** | Recall a group. Tap twice to center the map on it. |
| **Right-click** | Move to the ground under the pointer or approach and attack a spotted enemy. |
| **Right-drag** | Press at the destination, drag the arrow to set the final heading and release to confirm. **Esc** cancels the gesture. |
| **A + left-click** | Advance, stop to engage enemies on the way and resume when clear. |
| **B + F** | Switch area fire between HE and smoke. |
| **B + left-click** | Order area fire from selected M21, M8 Scott, M4 (105) and Churchill AVRE crews. |
| **Shift + order** | Queue an order after the current one. **S** stops the selection and clears its queues. |
| **F** | Send the whole formation to the pointer. |
| **Wheel / middle-drag** | Zoom around the pointer or pan the map. |
| **Home / End** | Recenter the view or show the full map. |
| **P** or **Alt + left-click** | Set a compass marker at the pointer. **Delete** clears it. |
| **T + left-click** | Call the selected support weapon. Right-click cancels an armed battery. |

**Placing a formation.** The point where you press marks the center. A movement of less than eight pixels counts as a click and leaves each driver facing along the route. Drag farther to preview the vehicles in formation. Drivers shift blocked positions to nearby open ground. Green lines show moves and red lines show attacks.

**Firing over cover.** Hold **B** and left-click the center of the area. Each compatible vehicle in range (**65–1200 m**) fires one round when ready. Other vehicles keep their orders. Use **Shift + B + left-click** for additional rounds. While holding **B**, press **F** to switch between HE and smoke. Queued orders keep the shell type selected when you clicked. Markers are for navigation only.

The shaded circle shows where shells can land. It widens with distance. When you select several vehicles, the preview shows the widest spread among the guns that can fire. For HE, keep allies outside the outer ring, which includes the blast radius.

### Time, reports and pause

- **Esc** cancels a drag or closes the map or command wheel. From the vehicle view it pauses training and offline play. In a LAN game, the menu opens over the live battle.
- **F1** opens the LAN player list.
- **Y** cycles through ×1, ×2, ×4, ×8 and ×16. Gunfire, a new contact or a guest joining returns you to ×1.
- **F5** saves the current battle in its own mode’s slot.
- **Enter** opens the report after victory. On the Normandy map after victory, use **Ctrl + Enter** to take control of a crew instead. **N** reopens the campaign travel options when available.

## Command wheel

Aim first. Hold **W**, move the mouse toward an icon and release **W** to give the order. To cancel, move back to the center before releasing, right-click or press **Esc**.

![The six command icons around the Sherman's sight, with the turquoise marker at the bottom](images/command-wheel.jpg)

| Icon | Order |
|---|---|
| Crosshair at the top | Designate the spotted enemy in your sights for your crews to attack. |
| Field gun at upper right | Call the 75 mm battery on the enemy in your sights. |
| Cross at lower right | Call the M3 recovery half-track to your vehicle. |
| Diamond at the bottom | Mark the point in your sights on the map and compass. This sets the same marker as **Alt + left-click** on the map and leaves crew orders unchanged. |
| Stop sign at lower left | Halt the selected crews. |
| Chevrons at upper left | Order the selected crews to follow you. |

**Who gets the order?** Attack, halt and follow apply to the other crews in your map selection. If only your own vehicle is selected, they go to the rest of the platoon. To leave a guard behind, select only the crews you want to bring along on the map, close it with **Tab**, then choose the chevrons.

## Spotting and combat

**Find the target.** The green circle on the map shows spotting range. The smaller blue circle shows proximity detection. A hollow red contact is obscured. Rain reduces visibility. Buildings and even ruined walls can stop a shot. Use the Jeep to scout from cover.

**Return fire.** When an enemy fires directly at your platoon, the crew under fire reports the shooter immediately. A visible muzzle flash lets you designate a gun beyond normal spotting range for six seconds. Smoke or cover can break contact sooner. Mortars and artillery can fire from behind cover using a separate observer.

**Drive a tank.** Move the mouse to scan through the driver's periscope. It follows the mouse directly, independently of the turret, and stops at the limits of the viewing port. Press **C** to face forward. Match the compass marks to the bearings on the panel below. Gold marks the hull, orange the turret and green the periscope.

**Looking through glass.** Dust and fine scratches stay fixed on the binoculars, gun sight and periscope as you look around or zoom. The commander's goggles show lighter wear around the edges on the turret roof. Looking toward the sun or an illumination flare can wash out distant shapes. Move the light behind cover or out of view to cut the glare. Moonlight gives a softer blue halo, while flames spread a warm glow. These effects also appear with the **Original** color setting.

**Under fire.** A round that hits the ground nearby can throw dust or mud onto the glass. Hits on armor leave finer specks, even when the tank takes no damage. The marks stay on the optic you were using and fade on their own. Rain washes them away faster.

**Turn the turret.** Right-click to move to the gun sight. The change takes one second. Use the wheel for 1× to 8× magnification. A small ivory dot shows where the crosshair will stop. It fades as the turret catches up. An arrow on the rim points toward a destination outside the sight. **AIM** shows the requested bearing and the angle left to turn (+ right, − left).

**Line up the shot.** Wait for the crosshair to reach your target. The gold circle shows how far the gun elevates automatically to compensate for range. Aim with the center of the crosshair and lead moving targets. A hit marker can also mean a ricochet. Try a side shot against heavy armor.

**Choose ammunition.** Press **F** to cycle through AP, HE, smoke (SMK) and the coaxial machine gun (COAX). The gun panel shows each count and highlights your selection. A fully stocked Sherman carries 23 AP, 23 HE and 10 smoke shells. Left-click to fire the selected weapon. You can fire the coaxial gun while the cannon reloads. Watch the breech on your right or wait for **READY**. Right-click again to return to the driver.

- **Machine guns** can destroy trucks and half-tracks. Short bursts pin exposed infantry, mortar teams and gun crews for 2.5 seconds after the last close round. Bullets can break a tank’s periscope but leave the hull intact.
- **AP** works best against tanks. Aim for a square hit on the side. AP deals only a third of its usual damage to buildings, infantry, field guns and light vehicles.
- **HE** works best against buildings, infantry, artillery and light vehicles. Keep friends clear of the blast. Hull armor stops the shell, but the shock can break tracks, optics, gun traverse or the gun itself. Blast damage and the chance of a breakdown fall with distance. A descending round that hits the roof can penetrate the thinner plate and destroy the tank. Mortar fire and bombs are especially dangerous from above.
- **Smoke** shells scatter bright white phosphorus fragments on impact. Their white trails spread into a smoke screen that blocks sight for 45 seconds. Each shot uses one smoke shell. When a type runs out, press **F** to choose another or resupply at an ammunition depot.

**Watch for damage.** Keep an enemy vehicle in your sights to see which parts are damaged. A tank with a broken main gun can still fire its coaxial machine gun. Crews can replace a damaged periscope in eight seconds while spares last.

**Crossing a town.** In Carentan and other large towns, check street corners and ground-floor windows before entering each junction. German rifle squads can fire a Panzerfaust at vehicles within **50 m** and throw grenades within **25 m**. Watch for sandbags on windowsills. Suppress the gunner while another tank crosses, or bring down the house to eliminate the garrison.

**Clearing a barricade.** Drive a tank through the logs to open the road for the rest of the platoon. Jeeps and armored cars have to detour until the barricade is crushed or destroyed by gunfire. Bomb craters force every vehicle to go around.

![The view through the periscope on a road between hedgerows](images/hedgerows.jpg)

### Calling for support

1. Open **Tab** and select an observer with a working radio. The target must be within that crew's spotting range.
2. Choose a weapon. Try the **75 mm** for a pillbox, the **105 mm** for a group or the **155 mm** for armor. Available support varies by mission. Aircraft cannot fly at night or in fog. In Ardennes missions, wait for **CLEAR** beside the map clock before calling in aircraft.
3. Check the impact delay and radius. Left-click the target area to confirm. **The strike stays at that location and can hit allies.** Wait for the last impact before advancing. Use **Recall** to send aircraft back for resupply.

## The Scott and the half-tracks

Choose a vehicle in **Skirmish** or at camp under **Manage squad**. In **Play → Missions**, press the slot number below after deployment. In a Normandy campaign, the order at the assembly point determines the vehicle shortcuts in battle.

| Vehicle | Normandy | Ardennes |
|---|---|---|
| M8 Scott | M25 · Slot 7 | A20 · Slot 4 |
| M3 Transport | M11 · Slot 9 | A26 · Slot 6 |
| M21 Mortar | M08 · Slot 7 | A11 · Slot 5 |
| M16 Quad .50 | M33 · Slot 7 | A05 · Slot 6 |

![From left to right, the M8, M3, M21 and M16 in winter whitewash](images/ardennes-support.jpg)

*From left to right, the M8 Scott, M3, M21 and M16 in the Ardennes.*

**M8 Scott.** The 75 mm howitzer fires HE through the sight. To lay smoke, use **B + F** on the map and issue an area fire order. Use **V** for the .50. The Scott can secure flags that require a tank.

**Half-tracks.** Look back to the left to reverse or to the right to see the rear compartment. Press **C** to face forward. **V** switches stations and stops the vehicle when you man the weapon.

**M3 Transport.** Use the .50 to cover the rifle team. Stop and press **M** to deploy it. The team holds its ground. Stop within **15 m** and press **M** to pick up survivors.

**M21 Mortar.** Zoom with the wheel. Check the range in the sight (**65–1200 m**) and left-click the ground, an enemy or a building. Aim at a wall, roof or occupied window to range on the center of the building. To fire over cover, select the M21 on the map and use **B + left-click**. The sight fires HE only. On the map, use **B + F** to switch area fire between HE and smoke. Keep friendly crews clear.

**M16 Quad .50.** Hold right-click to zoom the reflex sight. Hold left-click for 15 rounds per second across all four guns. **R** reloads **500 rounds** in total, 125 per gun.

## Reading your orders

Before deployment, check the start time and weather. Complete the numbered tasks under **Victory** to win. **Optional** tasks earn extra points. Changing the starting point updates the map and hides objectives already completed.

Match the compass numbers to the objectives on the map. Red **[M]** orders are mandatory and brown **[O]** orders are optional. A gold rim marks the priority. In skirmishes, click an available order in the list to change the priority. Destroying a gun from a distance counts, but taking ground requires a crew on site.

**Ardennes assaults.** Check the upper left of the vehicle view or the orders on the tactical map. **Wave 2/3** means the second assault has started. **Armor NE** places the threat northeast of the flag. **Next in** counts down to the next wave. The last fraction counts destroyed targets toward your objective.

**Defend the shield.** Click the shield below the orders to center the map on a position you must hold. A white chevron means secure it first, a green check means defended, an empty yellow shield means unguarded and an orange cross signals an attack.

A red exclamation mark starts a **60-second countdown**. Send a unit within **120 m** of the center or clear all enemies within **55 m** to reset it. In M09, leave a defender at Bretteville when the rest of your platoon moves to Norrey.

### Between campaign missions

After victory, choose **Drive manually** to take the outgoing platoon to the next camp. The travel map shows a suggested road route when available. A dashed line indicates a direct bearing. Black outlines mark bridge decks and red spans are closed. Follow the red marker to the blue rally flags. Any driver can reach the rendezvous for the team. **N** reopens the travel choices on the road.

**Fast travel** skips the rest of the drive. **Esc** returns to the field for optional objectives or camp service. Your vehicles keep their damage, fuel and ammunition through the drive. Even if you lose the last vehicle after winning, you can continue from the report.

Both routes lead to **Prepare platoon**. Use the arrows to change models or take up to **nine vehicles**. Click **Drive** to choose your starting vehicle, marked **You**. **Default** restores the starting formation. **Previous layout** reuses compatible models. In co-op, the host chooses the roster. Extra players observe until a vehicle becomes available.

- **Reinforcements** need free places in your platoon. Leave three places open in M02 or two in M07, M36 and M40 to receive the full group.
- **Crew selection** appears when experience varies among active or reserve crews. More experienced AI crews react faster to threats. Use the arrows to swap crews.

Crews keep their experience in reserve. Vehicles arrive in working order with the supplies issued for the new assignment. The operation clock starts when you deploy. Reaching an assembly point leaves the camp capture and service rules unchanged. Existing saves finish their current battle with their original orders and enter preparation at the next campaign handover.

### Reading the front

Use **Territory** on the tactical map to show or hide control. Blue marks American and other Allied ground. Red marks German ground. Ochre hatching indicates a disputed sector. Unshaded land has no reliable report. The date beside the legend gives the day and month of the strategic estimate. The first beachheads are approximate. Confirmed objectives can change local control. The map shows reported control independently of hidden enemy positions and the ownership of individual camps.

Watch for passing trucks, scouts and infantry. The map shows the routes of independent units. They can come under fire, call for help, move again under smoke or turn back. Each optional supply truck that gets through earns 50 campaign points. A delivery within 6.5 km of the next assembly point gives each vehicle one extra spare if that assignment follows within five days.

### Normandy field missions

Choose **Play → Missions → Normandy → Prepare field mission** to try campaign orders in a separate mission save. **View mission orders** still offers the original standalone missions and their alternate starts.

| Operation | How to help |
|---|---|
| M07 | Cover the withdrawal of two trucks, destroy six Panzer IVs and fall back to Les Buissons. |
| M08 | Select the M21. Use **B + left-click** on the map for area fire and **B + F** to switch between HE and smoke. Get two rifle teams into Pointe du Hoc. |
| M11 | Collect groups A, B and C of the 101st. Stop an M3 within 15 m and press **M**. Unload with the same key within 58 m of Carentan. Two groups are required. One M3 can make several trips. |
| M12 | Bring an M3 for the optional rescue. Take the stranded crew to Amaye. |
| M14 | Find the mortar as it changes firing positions near Azeville. Silence it and the battery. |
| M15 | Cross the Douve and meet the trucks on the approach to Barneville. Escort two through. |
| M20 | Suppress the defenders or lay smoke. Two infantry teams must hold Hill 122 together. Your tanks can stay back. |
| M26 | Link up with a surviving allied tank at Le Mesnil-Frémentel. |
| M28 | Crush the barricade or cover a detour. Two trucks must get through to Saint-Gilles. |
| M32 | Take a Jeep or armored car close enough to see the patrol, or inspect a cleared summit. Bring that scout back to the trail. |
| M34 | Cover two ammunition trucks while each unloads for five uninterrupted seconds at Hill 314. |
| M41 | Track each of four aircraft with the M16. Hit it before bomb release to protect the bridge. Cover at least one truck across. |

See the [Normandy campaign guide](normandie_campaign/campaign.md) for the beach exits, road encounters and a mission-by-mission list of camps. The [road guide](normandie_campaign/roads.md) explains map colors. The [countryside guide](normandie_campaign/countryside.md) shows which obstacles you can drive through.

## Repairs and replacements

Check the instruments below the periscope. The red triangle on the vertical gauge shows remaining fuel. A red light identifies a damaged component. A lit **Fuel tank** indicator means a leak.

- **Repair a tank with a Jeep.** Park both vehicles within 15 m of each other and keep them still for 20 seconds.
- **Repair, refuel and rearm.** Break contact, then use the cross on the command wheel or select a crew on the map and choose **Call recovery**. If the call is denied, move behind cover. An unseen enemy may have a clear shot at you.
- **Meet the recovery M3.** The half-track arrives after 30 seconds. Click the blue cross or the parked M3 on the map to gather selected vehicles. Stay within 50 m while it works. Gray icons mark queued jobs and a gold ring shows progress. Move everyone away to dismiss it.
- **Replace a loss or change vehicles.** Open **Tab → Camps**. Send a vehicle to an open tent marker, park within 50 m for five seconds and keep enemies more than 70 m away. Leave a vehicle parked, choose **Manage squad**, assign models to eligible slots and confirm with **Rebuild squad**.
- **After the beach exit.** The roadside camp unlocks when you reach the marked exit. You can still capture it and change vehicles while pursuing optional objectives. Press **Enter** when you are ready for the report.

## Saving and resuming

The game saves battles on deployment, about once per simulated minute, on offline pause and on exit. LAN saves belong to the host. Training has one separate battle save. Deploying a new exercise replaces that save. Completed exercises stay in your profile. Use **F5** or **Esc → Save game** for a manual battle save.

| File | How to continue |
|---|---|
| `campaign.json` | **Resume campaign** for Normandy |
| `ardennes.json` | **Resume campaign** for the Ardennes. Choose the theater if both saves exist. |
| `quick.json` | **Play → Missions → Normandy → Resume mission** for a single mission or phase |
| `ardennes-quick.json` | **Play → Missions → Ardennes → Resume mission** |
| `skirmish.json` | **Play → Skirmish → Normandy → Resume skirmish** |
| `ardennes-skirmish.json` | **Play → Skirmish → Ardennes → Resume skirmish** |
| `training.json` | **Play → Training → Resume training** |
| `progress.json` | Settings, training results and campaign unlocks load automatically. |

On Windows, look in `%AppData%\track-attack\`. On Linux, look in `$XDG_CONFIG_HOME/track-attack/`, usually `~/.config/track-attack/`. If a battle save is unreadable, the game checks its previous `.bak` copy, then the original French filenames and their backups.

**Esc → Restart** in the Normandy campaign offers **Original condition** or **Repair and resupply**. Both restore your roster and crew experience from the start of the operation. Choose **Change starting platoon** to return to preparation without repeating the drive. In other modes, restart begins a new attempt immediately.

## Building from source

On Linux x86-64 or ARM64, install GNU Make, curl, tar, gzip and sha256sum. Run `make init` from the repository root to download dependencies and install Go locally if missing. Use `make run` to build and play. Launch again with `./bin/track-attack`.

To build without launching, use `make native`, `make windows` or `make linux-arm64`. Use `make build` for all three. On Linux x86-64, `make package` bundles the game, license and PDF manual. See the [packaging instructions](../README.md#building-the-manual-and-archives) for dependencies and other platforms.

## Credits and license

[Track Attack](../README.md) · [Project license](../LICENSE) · [Audio credits](../licenses/audio.md) · [Library and font licenses](../licenses/)

The Normandy road network uses [adapted IGN ROUTE 500® data, edition of 3 November 2021](normandie_campaign/roads.md#sources-and-limits), under the Licence Ouverte / Open Licence.

The Ardennes map includes [adapted Top10Vector road data](../licenses/ardennes-roads.md) from the National Geographic Institute (NGI), Belgium, under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

# ![Track Attack — Armored Command](docs/images/track-attack.jpg)

**Drive a tank. Command the platoon.** Play solo or [team up with three friends on a LAN or VPN](docs/manual.md#lan-co-op). Track Attack combines first-person tank combat and real-time tactics in Normandy and the Ardennes in 1944–45. Take the wheel of a Willys Jeep, spot a gun through your binoculars, then jump into a Sherman and take the shot yourself.

**Windows x64 · Linux x86-64 · Raspberry Pi 64-bit** &nbsp; [Player manual](docs/manual.md) · [Controls](docs/manual.md#default-controls)

## Share the platoon

Deploy in a mission, campaign or skirmish and press **Esc** to see your join code. The battle keeps running. Friends on the same network choose **Play → Join LAN game**, click **Join** and enter the code. On a VPN, use **Next address** to select the VPN interface and **Copy invitation** to share the address and code. Friends can paste it in **Play → Join LAN game → Direct Connect**. The host listens on UDP port **39742** by default. Press **F1** to see who is driving each vehicle. Training stays solo.

## Who stays behind at Bretteville?

It's midnight. You have three Fireflies, three Shermans, a Jeep and an armored car. Your orders are to hold Bretteville. At dawn, Panthers will attack Norrey.

| ![Eight vehicles west of Bretteville on the tactical map](docs/images/bretteville-map.jpg) | ![The church at Bretteville through a Firefly's periscope at night](docs/images/bretteville.jpg) |
|:---:|:---:|
| *Plot the approach on the map.* | *Take the lead Firefly into town.* |

Leave a Sherman to guard the church and send the Fireflies south. Or keep your best gun in the village and trust the others to flank the Panthers. **The clock keeps running while you give orders.** If the enemy takes Bretteville, the fight at Norrey is over too.

## From the landing craft to Le Havre

| ![Approaching Sword Beach alongside landing craft carrying infantry](docs/images/sword-beach.jpg) | ![A Willys Jeep beside a Sherman on a road through the hedgerows](docs/images/hedgerows.jpg) |
|:---:|:---:|
| *Sword Beach, 6 June 1944* | *On the road to the church depot* |

Choose your landing at **Utah, Omaha, Gold, Juno or Sword**. Follow the front across a 42 × 30 km map. Cover a rifle section with an M21 mortar, bring the 101st back to Carentan by half-track or defend a bridge with the Quad .50.

After a victory, drive to the next assembly point or take fast travel. At camp, [choose a new platoon](docs/manual.md#between-campaign-missions) for the assignment. Crews keep their experience even when they sit out a battle. Liberate Rouen to unlock the final assault on **Le Havre**.

## Support the advance

| ![M8 Scott, M3, M21 and M16 in a Normandy field](docs/images/normandy-support.jpg) | ![The same vehicles in winter camouflage](docs/images/ardennes-support.jpg) |
|:---:|:---:|
| *Normandy · Olive and dark green* | *Ardennes · Winter whitewash* |

Drive the **M8 Scott** into position and screen the road with smoke. Unload the **M3** rifle team, fire the **M21** mortar from behind a hedge or cover the crossing with the **M16** quad .50. [Find the vehicles and learn their controls](docs/manual.md#the-scott-and-the-half-tracks).

Press **V** to leave the [driver’s seat](docs/images/half-track-driver.jpg) and man the weapon. Use the [M21 mortar sight](docs/images/m21-sight.jpg) to check range or the [M16 reflex sight](docs/images/m16-sight.jpg) to aim all four guns.

## One battle tonight?

- **Try the crossing.** Two Shermans, one Jeep and a bridge under fire. Get any one of them to the flag in *The church depot*.
- **Go straight to the action.** Choose **Play → Missions** for a single battle in Normandy or the Ardennes. Both campaigns keep their own saves.
- **Make your own raid.** Choose **Play → Skirmish**, select Normandy or the Ardennes, then pick up to six vehicles and set the weather. Try hunting a convoy in the fog with no air cover.

[Play your first mission](docs/manual.md#your-first-mission) · [Explore Normandy](docs/normandie_campaign/campaign.md) · [Fight in the Ardennes](docs/ardennes_campaign/campaign.md) · [Credits and license](docs/manual.md#credits-and-license)

## Download a tagged build

Open [Releases](https://github.com/laulin/track-attack/releases) and download the Windows x64, Linux x86-64 or Linux ARM64 archive under **Assets**. Extract the archive before launching the game.

Pushing a new tag starts **Build tagged game** in GitHub Actions and publishes the three archives. To build an existing tag, select **Run workflow** on `main` and enter the tag name. The main menu shows the tag after the commit hash. Local builds made with `make build` omit the tag by default.

## Building the game

On Linux x86-64 or ARM64, install GNU Make, curl, tar, gzip and sha256sum. Run these commands from the repository root.

```sh
make init
make build
```

`make init` downloads the Go modules. It uses Go 1.26 or later from your PATH when available. If Go is missing, it downloads the official Go distribution, checks its SHA-256 digest and installs it under `.local/go`. This local installation takes precedence for Make targets and leaves your system PATH unchanged.

`make build` runs initialization automatically and writes all three binaries to `bin/`. Use `make native` to build only for your computer or `make run` to build and play. The game build does not require the PDF tools.

## Building the manual and archives

On Ubuntu, install `python3-venv`, `libpango-1.0-0`, `libpangoft2-1.0-0` and `fonts-dejavu-core` for the manual. Run `make manual` to generate `bin/manual.pdf` from [the Markdown manual](docs/manual.md) and its images. The first run installs the Python dependencies in `.local/manual-env`.

On Linux x86-64, run `make package` for the native archive or install zip and run `make packages` for all three platforms. Each archive contains the executable, `manual.pdf` and a single `LICENSE` file with the project license and third-party notices.

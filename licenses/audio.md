# Track Attack audio credits

The menu track (`main_menu.mp3`) comes from [Pixabay Music](https://pixabay.com/music/orchestral-war-war-music-635426/). Freesound recordings were trimmed, filtered, resampled and mixed for the game.

| Original recording | Creator | License |
|---|---|---|
| [Eight-cylinder engine idling.wav](https://freesound.org/people/Lumamorph/sounds/636066/) | Lumamorph | [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) |
| [vehicle truck land rover v8 engin startup idle running](https://freesound.org/people/jerry.berumen/sounds/772826/) | jerry.berumen | [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) |
| [Jeep Engine #1.wav](https://freesound.org/people/deleted_user_4401185/sounds/253440/) | © Adam Wayne Gistarb | [CC BY 3.0](https://creativecommons.org/licenses/by/3.0/) |
| [xm360_canon_shot_2_no_echo.flac](https://freesound.org/people/qubodup/sounds/67528/) | qubodup | [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/) |
| [Tank fire Mixed.wav](https://freesound.org/people/GaryQ/sounds/127845/) | GaryQ | [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/) |
| [Tank Explosion](https://freesound.org/people/unfa/sounds/231765/) | unfa | [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/) |
| [50 Cal MG](https://freesound.org/people/qubodup/sounds/239138/) | qubodup | [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/) |
| [Ar15-Real Recording.wav](https://freesound.org/people/SuperPhat/sounds/432366/) | SuperPhat | [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/) |
| [metal hinge deadbolt latch slide open close door wall tight hallway echo.wav](https://freesound.org/people/kyles/sounds/407320/) | kyles | [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/) |
| [Metal Dropping](https://freesound.org/people/haydenrem/sounds/557587/) | haydenrem | [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/) |
| [Brass bullet shell casing drop onto concrete, multiple takes](https://freesound.org/people/GrayJoy/sounds/210102/) | GrayJoy | [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/) |
| [METAL SFX & FOLEY, Metal slide, clunk and clink (door bolt).wav](https://freesound.org/people/Alexbuk/sounds/391794/) | Alexbuk | [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/) |
| [Dead tree cracking & falling to the ground in forest #1](https://freesound.org/people/ozymandias37/sounds/867699/) | ozymandias37 | [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/) |
| [Rocks - Crumbling / Falling - Designed Rocks](https://freesound.org/people/GregorQuendel/sounds/555048/) | GregorQuendel | [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) |
| [20250906_20h25 Gergueil bird](https://freesound.org/people/Sadiquecat/sounds/826310/) | Sadiquecat | [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/) |
| [Rain on leaves](https://freesound.org/people/SamsterBirdies/sounds/584272/) | SamsterBirdies | [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/) |
| [falling water drops in the metal sink](https://freesound.org/people/dzontra015/sounds/467709/) | dzontra015 | [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/) |
| [Rain dropping on metal surface.WAV](https://freesound.org/people/BonnyOrbit/sounds/399683/) | BonnyOrbit | [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/) |

## Weapon recordings

| Recording | Creator | In-game use |
|---|---|---|
| 50 Cal MG (239138) | qubodup | M2 .50 and M16 quad mount |
| [072807 Heavy Machine Gun 50 Caliber (39765)](https://pixabay.com/sound-effects/film-special-effects-072807-heavy-machine-gun-50-caliber-39765/) | freesound_community | Alternate .50 preview only |
| 076415 Light Machine Gun M249 (39827) | freesound_community | Browning M1919A4 |
| Mortar (96223) | freesound_community | M21 and mortar team launches |
| MG42 Sound Effect (287471) | sovetsky_rastov72 | Machine gun nests, bunkers and half-track escorts |

Run `python3 tools/weapon_audio.py` with FFmpeg, NumPy and SciPy to rebuild the M1919, mortar and MG42 WAVs from the original MP3s in `src/assets/audio`. The script mixes three single shots into MG42 bursts of 7, 10 and 13 rounds at 50 ms intervals. It saves an isolated MG42 shot and the alternate .50 as `mg42.wav` and `heavy-preview.wav` in `.local/audio`, leaving the game's `heavy.wav` unchanged.

## Thunder and vehicle sounds from Pixabay

| Recording | Creator | In-game use |
|---|---|---|
| [Thunder Clap (521194)](https://pixabay.com/sound-effects/film-special-effects-thunder-clap-521194/) | u_q2hb2391vb | Close thunder |
| Thunder Strike (124463) | universfield | Close thunder |
| [Big Thunder Clap (99753)](https://pixabay.com/sound-effects/nature-big-thunder-clap-99753/) | freesound_community | Mid-distance thunder |
| [Peals of Thunder (191992)](https://pixabay.com/sound-effects/nature-peals-of-thunder-191992/) | universfield | Mid-distance thunder |
| [Distant Thunder (405128)](https://pixabay.com/sound-effects/nature-distant-thunder-405128/) | capaholiczsfx | Distant thunder |
| [Distant Thunder Clap Gentle (72248)](https://pixabay.com/sound-effects/nature-distant-thunder-clap-gentle-72248/) | freesound_community | Distant thunder |
| [Assault Rifle Reload (104296)](https://pixabay.com/sound-effects/film-special-effects-assault-rifle-reload-104296/) | freesound_community | Machine gun belt change and bolt lock |
| [Metal Sheet Moving (81835)](https://pixabay.com/fr/sound-effects/films-et-effets-sp%C3%A9ciaux-metal-sheet-moving-81835/) | freesound_community | Tank hatch opening and closing |

Run `python3 -B tools/storm_and_vehicle_audio.py` with FFmpeg, NumPy, SciPy and the eight original MP3s in the repository root to rebuild these effects. The script trims and levels the thunder, decodes the complete stereo reload at its original speed and combines a reversed slide with a lower-pitched impact for the closing hatch.

## Vehicle engines and guns

Run `python3 -B tools/vehicle_audio.py` with NumPy and SciPy to rebuild the vehicle loops and gun reports. The source takes in `tools/audio/` are separate from the final WAVs embedded in the game.

- OpenAI Sound generated the radial, diesel, six-cylinder and V12 engine takes, the track links, and the light cannon, high-velocity gun and howitzer takes. These are sound designs for the game. Vehicle variants with the same powerplant or gun family can share a mix.
- The original `sherman.wav` combines recordings by Lumamorph and jerry.berumen. The original `stuart.wav` uses two offset takes by jerry.berumen. The original `jeep.wav` uses Adam Wayne Gistarb’s recording. The new loops mix filtered sections of these recordings with the generated engines and synthesized exhaust pulses. The fighter-bomber mixes the original synthesized aircraft engine with the radial take.
- Gun reports combine the new takes with the game's original `cannon.wav` using different attack levels, time offsets, playback speeds and filters. Machine guns and mortars keep their existing audio.

## How the other recordings are used

- `artillery.wav` mixes cannon fire and explosions with GregorQuendel’s rock sounds under CC BY 4.0, using filters, time offsets and speed changes. Distant battles use qubodup’s Browning, unfa’s explosion and the game’s cannon.
- `selector.wav` uses a short, filtered latch click from the original belt sound.
- `shell.wav` and `damage.wav` combine synthesized sounds with recordings by haydenrem and Alexbuk. Equipment damage also uses samples by kyles and GrayJoy.
- SamsterBirdies supplied the exterior rain and its filtered interior version. Drops hitting the helmet combine recordings by dzontra015 and BonnyOrbit.
- The radio, incoming shells, hit confirmation, ricochets, ground impacts and wind were synthesized for the game.
- OpenAI Sound generated the surf, river current and water impacts. The game uses trimmed and levelled impacts and crossfaded ambience loops.

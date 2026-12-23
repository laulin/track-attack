# Sherman M4 : la bataille des Ardennes

Spécification de la carte de campagne et des missions. Version 1, 22 décembre 2026.

![Carte complète](carte_ardennes_sherman_m4.png)

Ce document décrit ce que le jeu doit contenir : 173 lieux, 38 missions, les cibles, les effectifs et les positions. Il va avec deux fichiers : la carte `carte_ardennes_sherman_m4.png` et les données `carte_ardennes.json`, qui contiennent les mêmes lieux avec en plus les tracés des routes, rivières, forêts, frontières et fronts.

**Comment lire les chiffres.** Les colonnes « historique » reposent sur les sources citées en fin de document. Les colonnes « jeu » (effectifs, distances, points de vie, horaires de vagues) sont des choix de conception, réduits pour rester jouables. Les deux ne se mélangent jamais dans un même tableau sans être nommés.

## Sommaire

1. Codes du jeu à conserver
2. Le monde compressé
3. Terrain et réseau
4. Campagne : cinq phases
5. Effectifs historiques
6. Effectifs en jeu
7. Véhicules et armes
8. Lieux et cibles par secteur
9. Ponts
10. Missions
11. Règles de victoire et score
12. Format des données
13. Liste de contrôle
14. Limites et sources

## 1. Codes du jeu à conserver

Le jeu de Loriciel (1989) comporte trois campagnes, dont une dans les Ardennes. Voici ce que l'on reprend, et ce que l'on étend pour une carte unique.

| Élément | Jeu d'origine | Attendu ici |
|---|---|---|
| Véhicules commandés | Jusqu'à 4 Sherman (touches 1 à 4) et 2 jeeps (touches 5 et 6) | Identique : 6 emplacements au maximum, types variables selon la mission |
| Pilotage | Manuel, ou automatique vers un point choisi sur la carte | Identique ; le pilote automatique suit le graphe routier du JSON |
| Vues | Intérieur, extérieur, lunette, caméras annexes | Identique, avec lunette x3 |
| Écrans | Dégâts, carte, radio, pause | Identique |
| Carte | Cases repérées par une lettre et un nombre (G12, C14...) | Identique : colonnes A à N, lignes 1 à 13, cases de 2 km de jeu |
| Artillerie | Demandée par radio sur une zone, tir après une minute environ | Identique : délai de 60 s, 30 s pour les missions qui le précisent |
| Jeep | Rapide, voit deux fois plus loin que le Sherman | Identique : portée de vue x2, blindage nul |
| Ravitaillement | Dans un camp ami, un char à la fois ; réparation si pièces disponibles | Identique |
| Capture | Un Sherman touche le drapeau ennemi | Identique ; il faut que la garnison à moins de 150 m soit neutralisée |
| Dégâts | Chenille touchée : le char tourne sur place. Optique remplaçable 5 fois | Identique |
| Pièges | Mines, ponts détruits | Identique ; la neige et la boue remplacent le sable mou |
| Cibles | Casemates, batteries, camps, ponts, drapeaux | Identique, plus dépôts, gares, colonnes de camions et PC |
| Relief | 3D simple en polygones, Ardennes un peu vallonnées | Sol totalement plat, sur votre demande (voir 3.1) |

## 2. Le monde compressé

- Zone réelle : environ 121 km d'est en ouest sur 114 km du nord au sud, de Dinant à Bitburg et de Liège à Luxembourg.
- Monde de jeu : **28 x 26 km**, soit 14 colonnes sur 13 lignes.
- Repère : origine au coin sud-ouest, `x` vers l'est, `y` vers le nord, en mètres. Case A1 au nord-ouest. Azimut 0 au nord, 90 à l'est.
- Échelle des objets : 1:1. Un Sherman mesure 5,9 m, une rue 8 m. Seules les distances **entre** les lieux sont compressées.

### 2.1 Loi de compression

La compression n'est pas uniforme. Avec une échelle fixe, les villages autour de Bastogne se toucheraient et la route d'Arlon resterait vide. La règle appliquée à chaque paire de lieux voisins est :

```
distance_jeu_km = 0,47 x distance_réelle_km ^ 0,66
```

Un calcul par moindres carrés place ensuite tous les lieux en gardant leurs directions réelles. Contrôles effectués : aucune inversion entre lieux voisins (nord, sud, gauche, droite respectés) et 615 m au minimum entre deux lieux.

| De | À | Réel (vol d’oiseau) | Jeu (vol d’oiseau) | Facteur | Trajet routier en jeu | Durée à 40 km/h |
|---|---|---|---|---|---|---|
| Stoumont | La Gleize | 2,8 km | 0,83 km | 1/3,4 | 0,8 km | 1 min |
| Krinkelt-Rocherath | Büllingen | 4,4 km | 1,14 km | 1/3,8 | 1,1 km | 2 min |
| Bastogne | Foy | 4,5 km | 1,27 km | 1/3,5 | 1,3 km | 2 min |
| Bastogne | Noville | 7,4 km | 2,04 km | 1/3,6 | 2,0 km | 3 min |
| Dinant | Celles | 7,5 km | 1,62 km | 1/4,6 | 1,6 km | 2 min |
| Marche-en-Famenne | Hotton | 8,5 km | 1,82 km | 1/4,7 | 1,8 km | 3 min |
| Saint-Vith | Vielsalm | 15,1 km | 3,55 km | 1/4,3 | 3,9 km | 6 min |
| Bastogne | Clervaux | 23,1 km | 5,18 km | 1/4,4 | 5,2 km | 8 min |
| Bastogne | Arlon | 36,3 km | 7,27 km | 1/5,0 | 7,7 km | 12 min |
| Hallschlag | Stoumont | 45,3 km | 10,76 km | 1/4,2 | 13,1 km | 20 min |
| Dasburg | Dinant | 90,1 km | 19,34 km | 1/4,7 | 21,3 km | 32 min |
| Hallschlag | Liège | 69,5 km | 14,79 km | 1/4,7 | 16,9 km | 25 min |

### 2.2 Temps

- Une mission dure de 8 à 20 min. L'horloge historique avance par paliers entre les vagues, jamais en continu.
- Option « accélérer » x2 et x4 quand aucun ennemi n’est à moins de 2 000 m.
- En mode campagne libre, 1 jour historique = 6 min de jeu, soit environ 4 h 20 pour les 44 jours.

## 3. Terrain et réseau

### 3.1 Sans relief : ce qui remplace les collines

Le sol est un plan à `y = 0` (axe vertical). Le relief a pourtant décidé de nombreux combats. On le remplace par des règles simples :

| Réalité | Remplacement en jeu |
|---|---|
| Crête (Elsenborn, colline 500, cote 510) | Zone circulaire de 200 m : portée de vue +50 %, bonus de camouflage. Type « Hauteur » |
| Pente boisée | Polygone de forêt : bloque la vue et les obus au-delà de 30 m |
| Vallée encaissée (Amblève, Salm, Our) | Rivière infranchissable et route unique bordée de forêt |
| Lacets (Clervaux, Dochamps) | Route en virages : vitesse limitée à 15 km/h sur les 400 derniers mètres |
| Horizon | Brouillard de distance réglé par mission, de 200 à 2 000 m |

### 3.2 Surfaces

| Surface | Vitesse | Remarque |
|---|---|---|
| Route nationale | x1 (40 km/h) | 8 m de large, bordée de poteaux |
| Route secondaire | x0,75 | 5 m de large ; deux chars ne se croisent pas |
| Champ gelé | x0,55 | Phases 3 à 5, et phase 2 à partir du 23 déc. |
| Champ boueux | x0,35 | Phases 1 et 2 jusqu'au 22 déc. ; risque d'enlisement de 2 % par minute |
| Neige profonde | x0,35 | Phase 5 ; traces visibles pendant 2 min |
| Verglas sur route | x0,7 | Phases 4 et 5 ; glissade au freinage |
| Forêt | interdit aux blindés | Infanterie seulement ; lisière franchissable sur 15 m |
| Rivière | interdit hors pont ou gué | Gué placé à 400 m du pont quand un pont vital est détruit |

### 3.3 Réseau

- 303 tronçons routiers, 508 km au total. Tous les lieux sont reliés entre eux.
- 19 rivières : Meuse, Ourthe, Ourthe orientale, Ourthe occidentale, Amblève, Warche, Salm, Lienne, Aisne, Vesdre, Rur, Our, Sûre, Wiltz, Clerve, Lesse, Lomme, Moselle, Prüm.
- 86 ponts destructibles.
- 364 polygones de forêt, soit 14 % du monde, dont 46 massifs nommés.

### 3.4 Style graphique

- Polygones pleins sans texture, palette limitée : neige `#E3E7E1`, forêt `#6E8C74`, eau `#4C86B4`, route `#A8512B`, ciel gris `#AEB8BE`, ciel clair `#8FB6D6`.
- Budget : 300 triangles par char, 40 par maison, 12 par arbre (tronc et cône). Une église se reconnaît à 1 500 m.
- Une ville compte 25 à 40 maisons, un village 8 à 14, un carrefour 1 à 3. Chaque lieu possède un bâtiment repère, listé dans les cibles.
- Chargement par case de 2 km : la case du joueur et ses 8 voisines.

## 4. Campagne : cinq phases

| Phase | Dates | Situation | Météo | Aviation alliée |
|---|---|---|---|---|
| P1 | 16-18 déc. | Rupture. Le front cède sur l’Our et dans la trouée de Losheim | Brouillard, boue, 500 m | non |
| P2 | 19-23 déc. | Le saillant se creuse. Bastogne encerclée le 21, Saint-Vith évacuée | Brouillard ; gel le 22, ciel clair le 23 | à partir du 23 |
| P3 | 24-26 déc. | Apogée devant Dinant. Bastogne dégagée le 26 | Grand froid, ciel clair, 1 500 à 2 000 m | oui |
| P4 | 27 déc. - 15 janv. | Contre-offensives. Bastogne reste le point le plus dur | Neige, verglas, 300 à 900 m | rare |
| P5 | 16-28 janv. | Jonction de Houffalize, reprise de Saint-Vith, retour sur l’Our | Neige profonde, éclaircies | oui le 22 |

**Code de contrôle.** Chaque lieu porte six lettres : situation au matin du 16 décembre, puis pendant chacune des phases P1 à P5. `A` = allié, `D` = allemand, `C` = disputé (combats ou changement de mains). Exemple : Bastogne `AACCCA`.

### Chronologie à déclencher

| Date | Événement | Effet en jeu |
|---|---|---|
| 16 déc., 5 h 30 | Barrage d’artillerie allemand, puis assaut général | Ouverture de la campagne, secteurs 1 à 3, 5, 10, 14 |
| 16 déc. | Ponts lourds de Dasburg et Gemünd terminés avant la nuit | Les blindés allemands peuvent franchir l’Our |
| 17 déc. | Büllingen, Honsfeld, Schönberg et Clervaux tombent | Dépôt de Büllingen perdu |
| 18 déc. | Ponts de Trois-Ponts et de Neufmoulin détruits | L’axe Peiper dévie vers La Gleize |
| 19 déc. | Reddition de deux régiments de la 106e DI dans le Schnee Eifel ; Stoumont pris | Secteur 5 : garnison retirée |
| 20 déc. | Noville évacué, Wiltz perdu, Echternach capitule | Trois drapeaux passent à D |
| 21 déc. | Bastogne encerclée ; attaque de Malmedy ; combat de Hotton ; repli de Saint-Vith | M08, M13 et M14 disponibles |
| 22 déc. | Attaque de la 3e Armée au sud ; Bastogne refuse de se rendre | Secteurs 12 et 13 ouverts |
| 23 déc. | Le ciel se dégage ; Baraque de Fraiture perdue | Appels aériens débloqués ; parachutages sur Bastogne |
| 24 déc. | Peiper abandonne La Gleize ; Manhay perdu ; 2. Panzer devant la Meuse | Épaves de La Gleize visibles sur la carte |
| 25 déc. | Celles repris ; percée détruite à Hemroulle | Apogée allemande passée |
| 26 déc., 16 h 50 | Les premiers Sherman atteignent Bastogne | Camp de Bastogne utilisable |
| 1er janv. | Opération Bodenplatte | Aucun appel aérien ce jour-là |
| 3 janv. | Attaque de la 1re Armée par le nord | M35 disponible |
| 16 janv. | Jonction à Houffalize | Début de P5 |
| 23 janv. | Saint-Vith repris | M38 disponible |
| 28 janv. | Fin de la bataille | Bilan de campagne |

## 5. Effectifs historiques
### 5.1 Forces en présence

| Date | Alliés : hommes | Alliés : chars | Alliés : chasseurs et canons d’assaut | Allemands : hommes | Allemands : chars | Allemands : chasseurs et canons d’assaut |
|---|---|---|---|---|---|---|
| 16 déc. | 228 741 | 483 | 499 | 406 342 | 557 | 667 |
| 24 déc. | env. 541 000 | 1 616 | 1 713 | env. 449 000 | 423 | 608 |
| 2 janv. | env. 705 000 | 2 409 | 1 970 | env. 401 000 | 287 | 462 |
| 16 janv. | 700 520 | 2 428 | 1 912 | 383 016 | 216 | 414 |

Pertes : environ 81 000 Américains (tués, blessés, disparus) et 1 400 Britanniques ; de 63 000 à plus de 100 000 Allemands selon les sources. Blindés : environ 800 chars alliés, et 527 à 554 chars, chasseurs et canons d'assaut allemands.

### 5.2 Ordre de bataille allemand

| Armée | Corps | Unités | Secteurs |
|---|---|---|---|
| 6. Panzerarmee (Dietrich) | LXVII. Armeekorps | 272. et 326. VGD | 1 |
|  | I. SS-Panzerkorps | 1. SS-Panzer, 12. SS-Panzer, 12. et 277. VGD, 3. Fallschirmjäger, Panzerbrigade 150 | 2, 3, 4 |
|  | II. SS-Panzerkorps | 2. SS-Panzer, 9. SS-Panzer | 6, 7, 11 |
| 5. Panzerarmee (Manteuffel) | LXVI. Armeekorps | 18. et 62. VGD | 5 |
|  | LVIII. Panzerkorps | 116. Panzer, 560. VGD | 7, 8, 10 |
|  | XLVII. Panzerkorps | 2. Panzer, Panzer-Lehr, 26. VGD | 8, 9, 10, 11 |
|  | XXXIX. Panzerkorps (ensuite) | 167. VGD, éléments de la 1. SS-Panzer | 11 |
| 7. Armee (Brandenberger) | LXXXV. Armeekorps | 5. Fallschirmjäger, 352. VGD | 12, 13 |
|  | LXXX. Armeekorps | 212. et 276. VGD | 14 |
|  | LIII. Armeekorps (ensuite) | 79. VGD, Führer-Grenadier-Brigade | 13 |
| Réserves engagées |  | Führer-Begleit-Brigade, 9. Panzer, 3. et 15. Panzergrenadier, 9. et 340. VGD | 5, 7, 9, 11 |

### 5.3 Ordre de bataille allié

| Armée | Corps | Unités | Secteurs |
|---|---|---|---|
| 1re Armée US (Hodges) | V Corps | 1re, 2e, 9e et 99e DI | 1, 2 |
|  | XVIII Airborne Corps | 82e Aéroportée, 30e DI, 7e DB, restes de la 106e DI | 4, 5, 6, 7 |
|  | VII Corps | 2e et 3e DB, 75e, 83e et 84e DI | 7, 8, 9 |
| 3e Armée US (Patton) | VIII Corps | 101e Aéroportée, 28e DI, 9e et 11e DB, 87e DI, 17e Aéroportée | 10, 11 |
|  | III Corps | 4e et 6e DB, 26e, 35e et 90e DI | 11, 12, 13 |
|  | XII Corps | 4e et 5e DI, 80e DI, 10e DB | 13, 14 |
| 21e Groupe d’armées | XXX Corps britannique | 29th Armoured Brigade, 6th Airborne, 51st et 53rd Divisions | 9, 7 |

Les rattachements ont beaucoup changé en six semaines. Le tableau donne l'affectation la plus utile pour le jeu.

### 5.4 Bataillons de Sherman jouables

| Unité | Bataillons | Engagements |
|---|---|---|
| Bataillons indépendants | 741st | Krinkelt-Rocherath |
|  | 740th, 743rd | Stoumont, La Gleize, Stavelot |
|  | 707th | Clervaux, Hosingen, Wiltz |
|  | 70th | Berdorf, Echternach |
|  | 771st | Verdenne |
|  | 702nd, 735th | Heiderscheid, Eschdorf |
| 2e DB | 66th et 67th Armored Regiments | Celles, Humain, Houffalize |
| 3e DB | 32nd et 33rd Armored Regiments | La Gleize, Manhay, Samrée |
| 4e DB | 8th, 35th, 37th | Chaumont, Warnach, Bigonville, Assenois, Lutrebois |
| 6e DB | 15th, 68th, 69th | Wardin, Magéret |
| 7e DB | 17th, 31st, 40th | Saint-Vith, Poteau, Manhay |
| 9e DB | 2nd, 14th, 19th | Clervaux, Allerborn, Saint-Vith, Waldbillig |
| 10e DB | 3rd, 11th, 21st | Noville, Magéret, Marvie, Berdorf |
| 11e DB | 22nd, 41st, 42nd | Chenogne, Houffalize |
| 29th Armoured Brigade | 23rd Hussars, 2nd Fife and Forfar Yeomanry, 3rd RTR | Dinant, Bure |

### 5.5 Repères de pertes par combat

| Combat | Donnée historique |
|---|---|
| Krinkelt-Rocherath | Le 741st Tank Bn annonce environ 27 chars détruits pour 11 Sherman perdus |
| Dom Bütgenbach | 47 chars allemands et 782 morts allemands comptés selon les Américains |
| Höfen, 18 déc. | 554 morts allemands comptés pour 5 Américains tués |
| Clervaux, 17 déc. | 4 Panzer IV contre 3 chars américains dans le premier accrochage |
| Noville | Environ 15 chars moyens américains contre au moins 30 chars allemands |
| La Gleize | 28 chars, 70 half-tracks et 25 canons abandonnés par Peiper ; 800 hommes repartent à pied |
| Baraque de Fraiture | 44 hommes sur 116 reviennent ; les 3 obusiers sont perdus |
| Saint-Vith | 7e DB US : 59 chars moyens, 29 légers et 25 automitrailleuses perdus |
| Chaumont, 23 déc. | 11 Sherman perdus |
| Warnach | 4 Sherman perdus, 135 Allemands tués |
| Bigonville | 328 prisonniers allemands |
| Heiderscheid, 23 déc. | 11 blindés allemands engagés, 7 détruits |
| Hemroulle, 25 déc. | 18 Panzer IV entrés dans les lignes, tous détruits |
| Verdenne, 25 déc. | 9 chars allemands détruits par une compagnie du 771st Tank Bn |
| Humain - Havrenne | 5 Panther détruits le 25 déc., nouvel assaut de 15 Panther le 26 |
| 2e DB US, 24-31 déc. | 5 chars légers et 22 moyens perdus ; 82 chars allemands revendiqués |
| Bure | 16 Sherman britanniques perdus ; 68 tués au 13th Parachute Bn |
| Wardin, 2 janv. | 15 Sherman de la 6e DB détruits par des Tiger II |

## 6. Effectifs en jeu

- Rapport indicatif : 1 blindé en jeu pour 2 à 8 blindés réels selon la taille du combat. Les petits accrochages sont à l'échelle 1.
- 1 section d’infanterie = 8 figurines, dont 1 Panzerfaust (allemande) ou 1 bazooka (américaine) et 1 mitrailleuse.
- Plafond d’unités actives : 12 blindés ennemis, 24 sections, 8 canons fixes, 20 camions. Au-delà, l’unité attend hors de vue.
- La force ennemie d’un lieu, donnée en section 8, est la garnison **à son maximum**. Elle apparaît quand le contrôle est `D` ou `C`. En `C`, on divise par deux. En `A`, elle est absente.
- Pendant une mission, les groupes listés en section 10 remplacent la garnison des lieux concernés.
- Renforts : une garnison non capturée revient à 50 % après 10 min.

Total des garnisons à leur maximum, toutes phases confondues, hors missions :

| Panther | Panzer IV | StuG III | Jagdpanzer IV | Tiger II | Jagdpanther | half-track |
|---|---|---|---|---|---|---|
| 120 | 146 | 107 | 16 | 14 | 2 | 49 |

| PaK 40 | Flak 88 | section | casemate | camion | Nebelwerfer |
|---|---|---|---|---|---|
| 52 | 27 | 513 | 22 | 46 | 4 |

### Disposition par défaut d'une garnison

Quand une mission ne donne pas de position précise, on place les unités autour du drapeau selon la direction de la menace (azimut `m`, vers le camp adverse le plus proche) :

| Unité | Distance au drapeau | Azimut | Comportement |
|---|---|---|---|
| Canon antichar, Flak 88 | 120 à 200 m | m ± 30° | fixe, camouflé, ouvre le feu à 600 m (88 : 1 500 m) |
| Chasseur ou canon d’assaut | 150 à 250 m | m ± 60° | embuscade en lisière, recule après 3 tirs |
| Char | 60 à 150 m | m ± 90° | mobile, contourne par le flanc |
| Sections | 20 à 100 m | réparties | maisons et tranchées ; Panzerfaust à moins de 60 m |
| Half-track, camion | 50 à 120 m | m + 180° | fuit vers le camp ennemi si attaqué |
| Casemate | 200 à 300 m | m | fixe ; détruite par 3 obus de plein fouet ou 155 mm |

## 7. Véhicules et armes

Valeurs de jeu simplifiées, en millimètres équivalents. Un obus perce si `pénétration x aléa(0,9 à 1,1)` dépasse le blindage de la zone touchée. La pénétration baisse de 12 % tous les 500 m.

### 7.1 Alliés

| Véhicule | Route | Champ | Avant caisse | Avant tourelle | Flanc | Arrière | Arme | Pénétration à 500 m | Obus | Coups pour détruire |
|---|---|---|---|---|---|---|---|---|---|---|
| M4A3(75)W Sherman | 40 | 22 | 90 | 90 | 40 | 38 | 75 mm M3 | 70 | 104 | 2 |
| M4A3(76)W | 40 | 22 | 95 | 90 | 40 | 38 | 76 mm M1 | 98 (HVAP 139, 4 obus) | 71 | 2 |
| M4A3E2 Jumbo | 35 | 18 | 180 | 180 | 76 | 38 | 75 mm | 70 | 104 | 4 |
| Sherman Firefly | 36 | 20 | 75 | 80 | 38 | 38 | 17 pounder | 140 | 77 | 2 |
| M4(105) | 38 | 20 | 90 | 90 | 40 | 38 | 105 mm explosif | explosif : casemates en 1 coup | 66 | 2 |
| M5A1 Stuart | 58 | 35 | 45 | 45 | 28 | 25 | 37 mm | 50 | 147 | 1 |
| M10 | 45 | 25 | 60 | 55 | 25 | 19 | 76 mm | 93 | 54 | 1 |
| M18 Hellcat | 75 | 40 | 15 | 20 | 13 | 13 | 76 mm | 98 | 45 | 1 |
| M36 | 42 | 24 | 60 | 75 | 25 | 19 | 90 mm | 126 | 47 | 1 |
| Jeep | 85 | 45 | 0 | 0 | 0 | 0 | mitrailleuse 12,7 mm | 15 | illimité | 1 |

### 7.2 Allemands

| Véhicule | Route | Champ | Avant caisse | Avant tourelle | Flanc | Arrière | Arme | Pénétration à 500 m | Obus | Coups pour détruire |
|---|---|---|---|---|---|---|---|---|---|---|
| Panzer IV H/J | 38 | 20 | 80 | 50 | 30 | 20 | 75 mm KwK 40 | 99 | 87 | 2 |
| Panther G | 46 | 28 | 140 | 110 | 45 | 40 | 75 mm KwK 42 | 124 | 81 | 3 |
| Tiger II | 38 | 18 | 230 | 185 | 72 | 65 | 88 mm KwK 43 | 185 | 84 | 4 |
| StuG III G | 40 | 20 | 80 | sans | 30 | 40 | 75 mm StuK 40 | 99 | 54 | 2 |
| Jagdpanzer IV | 38 | 20 | 125 | sans | 30 | 20 | 75 mm | 99 à 124 | 60 | 2 |
| Jagdpanther | 46 | 26 | 150 | sans | 50 | 40 | 88 mm PaK 43 | 185 | 57 | 3 |
| Half-track Sd.Kfz. 251 | 52 | 25 | 14 | sans | 8 | 8 | mitrailleuse | 8 | illimité | 1 |
| PaK 40 (canon) | fixe | fixe | 5 | sans | 0 | 0 | 75 mm | 99 | 40 | 1 |
| Flak 88 | fixe | fixe | 5 | sans | 0 | 0 | 88 mm | 110 | 40 | 1 |
| Panzerfaust (infanterie) |  |  |  |  |  |  | charge creuse | 200, portée 60 m | 1 |  |

**Conséquence voulue.** Le Sherman de 75 mm ne perce ni le Panther ni le Tiger II de face. Il faut le flanc, l'arrière, l'artillerie, un Firefly, ou un M36 qui vise la tourelle du Panther. Sur le Tiger II, le flanc ne cède qu'à moins de 500 m. C'est le ressort principal de Krinkelt, La Gleize et Wardin. Le Tiger I, l'ennemi vedette du jeu de 1989, était très rare dans les Ardennes : le Tiger II le remplace.

### 7.3 Appuis

| Appui | Délai | Effet | Usage |
|---|---|---|---|
| Batterie de 105 mm | 60 s | 12 obus sur 80 m de rayon | 2 par mission |
| Batterie de 155 mm | 75 s | 8 obus sur 60 m, endommage les blindés | 1 à 2 par mission |
| P-47 ou P-38 | 45 s | 2 passages, 2 blindés touchés au plus | Ciel clair ; risque de tir ami à moins de 200 m |
| Typhoon | 45 s | 8 roquettes | Secteur 9 |
| Fusée éclairante | 20 s | Visibilité 800 m pendant 60 s | Missions de nuit |

## 8. Lieux et cibles par secteur

Colonnes : **N°** (secteur-rang), **Case**, **x, y** en mètres, **Contrôle** (voir section 4), **Niv.** de difficulté. Le signe `~` indique des coordonnées réelles approchées à 1 ou 2 km. Les lieux de type Camp servent au ravitaillement du camp qui les tient.

### Secteur 1 : Monschau et Hautes Fagnes

V Corps US contre LXVII. Armeekorps.

| N° | Lieu | Type | Case | x, y | Contrôle | Niv. | Cibles et repères | Force ennemie en jeu | Repère historique | Missions |
|---|---|---|---|---|---|---|---|---|---|---|
| 01-01 | ~Kesternich | Village | L1 | 23940, 24270 | `CDDDDD` | ★★ | 2 casemates, 1 barrage de mines | 2 StuG III, 2 PaK 40, 3 sections, 2 casemates | Village du Westwall disputé par la 78e DI US depuis le 13 déc. ; verrou nord de la carte. |  |
| 01-02 | Monschau | Ville | L2 | 22480, 23350 | `AACAAA` | ★ | pont sur la Rur, PC de cavalerie | 4 sections, 1 StuG III | Tenu par le 38th Cavalry Squadron ; attaques du LXVII. Armeekorps repoussées les 16-18 déc. |  |
| 01-03 | ~Höfen | Village | L2 | 22810, 22820 | `ACAAAA` | ★★ | ligne de tranchées, 2 canons de 3 pouces | 4 StuG III, 3 half-tracks, 6 sections | Tenu par le 3e bataillon du 395th Infantry et le 612th TD Bn contre la 326. VGD. | M01 |
| 01-04 | ~Kalterherberg | Village | L2 | 22160, 22350 | `AAAAAA` | 0 | dépôt de munitions | aucune | Arrière immédiat de Höfen. |  |
| 01-05 | ~Hautes Fagnes (Belle-Croix) | Carrefour | K2 | 20180, 23080 | `ACAAAA` | ★ | carrefour, 2 zones de largage | 4 sections de Fallschirmjäger, 2 Panzerfaust | Opération Stösser : parachutage raté du groupe von der Heydte dans la nuit du 16 au 17 déc. |  |
| 01-06 | Eupen | Camp | J1 | 19400, 24610 | `AAAAAA` | 0 | PC du V Corps, dépôt | aucune | Base arrière alliée nord-est. |  |
| 01-07 | Verviers | Camp | I2 | 16640, 23680 | `AAAAAA` | 0 | gare, dépôt | aucune | Nœud ferroviaire et logistique de la 1re Armée. |  |
| 01-08 | ~Wahlerscheid | Carrefour | M3 | 24400, 21610 | `CDDDDD` | ★ | 6 casemates, poste de douane | 6 casemates, 2 PaK 40, 3 sections | Carrefour fortifié pris par la 2e DI US le 15-16 déc., évacué le 17. |  |

### Secteur 2 : Elsenborn et villages jumeaux

2e, 99e et 1re DI US contre 277., 12. VGD et 12. SS-Panzer.

| N° | Lieu | Type | Case | x, y | Contrôle | Niv. | Cibles et repères | Force ennemie en jeu | Repère historique | Missions |
|---|---|---|---|---|---|---|---|---|---|---|
| 02-01 | Elsenborn | Camp | L3 | 22230, 21030 | `AAAAAA` | 0 | camp militaire, parc d'artillerie | aucune | Camp et pivot de la défense nord. |  |
| 02-02 | ~Crête d'Elsenborn | Hauteur | L3 | 22870, 20650 | `AACAAA` | ★★ | 4 batteries d'artillerie, PC de tir | 3 StuG III, 5 sections | Position finale des 2e et 99e DI US à partir du 19-20 déc. ; jamais percée. |  |
| 02-03 | Krinkelt-Rocherath | Village | L3 | 23750, 20370 | `ACCDDD` | ★★★★ | 2 églises, carrefour de Lausdell | 5 Panther, 3 Jagdpanzer IV, 6 sections | Villages jumeaux ; combat de chars rue par rue contre la 12. SS-Panzer. | M02 |
| 02-04 | ~Losheimergraben | Carrefour | M4 | 24630, 18810 | `ACDDDD` | ★ | poste de douane, pont ferroviaire détruit | 2 StuG III, 5 sections, 1 PaK 40 | Tenu par le 394th Infantry jusqu'au 17 déc. |  |
| 02-05 | Büllingen | Village | L4 | 23020, 19490 | `ACDDDD` | ★★★ | dépôt de carburant, 2 pistes d'avions d'observation | 4 Panzer IV, 2 Panther, 3 half-tracks, 4 sections | Dépôt de carburant saisi par Peiper le 17 déc. |  |
| 02-06 | ~Dom Bütgenbach | Hauteur | L4 | 22470, 19790 | `AACAAA` | ★★★★ | manoir, 3 canons de 57 mm | 5 Panzer IV, 3 Jagdpanzer IV, 2 Jagdpanther, 6 sections | Domaine tenu par le 26th Infantry (1re DI US). | M03 |
| 02-07 | Bütgenbach | Village | K3 | 21950, 20130 | `AAAAAA` | 0 | dépôt, barrage du lac | aucune | Arrière de Dom Bütgenbach. |  |
| 02-08 | Waimes | Village | K4 | 20690, 20000 | `ACAAAA` | ★ | hôpital de campagne | 1 half-track, 2 sections | Route directe Malmedy-Bütgenbach. |  |
| 02-09 | ~Ondenval | Village | K4 | 21070, 18980 | `ADDDCA` | ★ | défilé boisé, 1 barrage | 2 StuG III, 2 PaK 40, 3 sections | Défilé rouvert à la mi-janvier pour laisser passer la 7e DB US vers Saint-Vith. |  |

### Secteur 3 : Trouée de Losheim

14th Cavalry Group et 99e DI US contre 1. SS-Panzer et 3. Fallschirmjäger.

| N° | Lieu | Type | Case | x, y | Contrôle | Niv. | Cibles et repères | Force ennemie en jeu | Repère historique | Missions |
|---|---|---|---|---|---|---|---|---|---|---|
| 03-01 | Hallschlag | Camp | N4 | 26070, 18080 | `DDDDDD` | ★ | dépôt, parc de réparation | 4 Flak 88, 6 camions, 4 sections | Base de départ de la 6. Panzerarmee. |  |
| 03-02 | ~Losheim | Village | M5 | 25290, 17920 | `DDDDDD` | ★ | 2 ponts, champ de mines | 2 casemates, 2 PaK 40, 3 sections | Entrée de la trouée de Losheim. |  |
| 03-03 | ~Lanzerath | Village | M4 | 24280, 18260 | `ACDDDD` | ★ | crête boisée, barrage | 1 StuG III, 5 sections | 18 hommes du 394th I&R Platoon retiennent environ 500 parachutistes le 16 déc. |  |
| 03-04 | ~Honsfeld | Village | L4 | 23460, 18790 | `ACDDDD` | ★★ | centre de repos, 3 canons antichars | 2 Panther, 2 Panzer IV, 4 half-tracks | Pris par Peiper à l'aube du 17 déc. |  |
| 03-05 | Manderfeld | Village | M5 | 24400, 17450 | `ACDDDD` | ★ | PC du 14th Cavalry Group | 2 StuG III, 4 sections | Évacué par la cavalerie américaine le 16 déc. |  |
| 03-06 | ~Wereth | Mémoire | L5 | 22680, 17750 | `ADDDDD` | - | aucune (lieu de mémoire) | aucune | Onze artilleurs noirs américains assassinés le 17 déc. |  |

### Secteur 4 : Vallée de l'Amblève (axe Peiper)

30e DI, 82e Aéroportée, 3e DB et génie US contre Kampfgruppe Peiper.

| N° | Lieu | Type | Case | x, y | Contrôle | Niv. | Cibles et repères | Force ennemie en jeu | Repère historique | Missions |
|---|---|---|---|---|---|---|---|---|---|---|
| 04-01 | ~Kaiserbaracke | Carrefour | K4 | 20120, 18260 | `ADDDDC` | ★★ | carrefour, panneau de signalisation | 2 Tiger II, 1 Panther, 3 half-tracks | Carrefour de la Rollbahn D, entre Recht et Ligneuville. |  |
| 04-02 | ~Ligneuville | Village | J4 | 19720, 18970 | `ACDDCA` | ★★★ | pont sur l'Amblève, hôtel du Moulin | 3 Panther, 2 Panzer IV, 3 half-tracks | Accrochage du 17 déc. entre Peiper et les trains de la 9e DB US. | M04 |
| 04-03 | ~Baugnez | Mémoire | J4 | 19890, 19720 | `ADDDCA` | - | aucune (lieu de mémoire) | aucune | Massacre de Malmedy : au moins 84 prisonniers américains assassinés le 17 déc. |  |
| 04-04 | Malmedy | Ville | J3 | 19240, 20370 | `AACAAA` | ★★★★ | pont sur la Warche, viaduc ferroviaire | 5 Panther maquillés en M10, 3 StuG III, 4 sections | Attaque de la Panzerbrigade 150 de Skorzeny le 21 déc. | M08 |
| 04-05 | ~Dépôt de Francorchamps | Dépôt | I3 | 17920, 20250 | `ACAAAA` | ★ | 12 îlots de jerricans | 2 half-tracks, 2 sections | Grand dépôt de carburant sur la route Stavelot-Francorchamps. |  |
| 04-06 | Francorchamps | Village | J3 | 18040, 21090 | `AAAAAA` | 0 | carrefour | aucune | Accès au dépôt et à Spa. |  |
| 04-07 | Spa | Camp | I3 | 16550, 21680 | `AAAAAA` | 0 | QG de la 1re Armée US | aucune | QG de Hodges, évacué le 18 déc. |  |
| 04-08 | Stavelot | Ville | I4 | 17750, 19430 | `ACCAAA` | ★★★ | pont de pierre sur l'Amblève, place | 2 Tiger II, 3 Panther, 4 sections | Pont pris le 18 déc., ville reprise le jour même et pont détruit dans la nuit du 19 au 20. | M05 |
| 04-09 | ~Wanne | Village | I4 | 17600, 18260 | `ADDDCA` | ★★ | PC de la 1. SS-Panzer | 2 Panzer IV, 2 StuG III, 3 sections | Point d'appui arrière de la LSSAH au sud de l'Amblève. |  |
| 04-10 | Trois-Ponts | Ville | I4 | 16650, 18710 | `ACCAAA` | ★★ | 3 ponts (2 Amblève/Salm, 1 viaduc) | 3 Panther, 2 half-tracks | Ponts détruits par le génie US le 18 déc. sous le nez de Peiper. |  |
| 04-11 | ~Petit-Coo | Village | I4 | 16790, 19400 | `ADCAAA` | ★ | pont, cascade | 1 Panzer IV, 4 sections | Cordon ombilical de Peiper, disputé par la TF Lovelady et le 117th Infantry. |  |
| 04-12 | La Gleize | Village | I4 | 16280, 19960 | `ADCAAA` | ★★★★ | église, château de Froidcour | 4 Tiger II, 4 Panther, 3 Panzer IV, 5 sections, 2 Flak | Dernier réduit de Peiper, évacué à pied dans la nuit du 23 au 24 déc. | M07 |
| 04-13 | ~Cheneux | Pont | H4 | 15910, 19420 | `ADCAAA` | ★ | pont sur l'Amblève | 2 Flak automotrices, 1 Panzer IV, 4 sections | Pris par le 504th PIR les 20-21 déc. |  |
| 04-14 | Stoumont | Village | H4 | 15460, 19840 | `AACAAA` | ★★★ | sanatorium Saint-Édouard | 4 Panther, 2 Panzer IV, 4 sections | Pris par Peiper le 19 déc., rendu le 22. |  |
| 04-15 | ~Gare de Stoumont | Carrefour | H3 | 14860, 20020 | `AACAAA` | ★★ | gare, barrage routier | 3 Panther, 2 half-tracks, 2 sections | Point extrême de Peiper vers l'ouest ; le 740th Tank Bn y arrête la colonne. | M06 |
| 04-16 | ~Pont de Neufmoulin | Pont | H4 | 14380, 19040 | `ACAAAA` | ★ | pont sur la Lienne | 1 Panther, 2 half-tracks | Pont d'Habiémont, détruit par le 291st Engineers le 18 déc. |  |
| 04-17 | Werbomont | Camp | G4 | 13350, 19080 | `AAAAAA` | 0 | zone de rassemblement | aucune | Rassemblement de la 82e Aéroportée. |  |
| 04-18 | Aywaille | Village | G3 | 13510, 21190 | `AAAAAA` | 0 | pont sur l'Amblève | aucune | Verrou de la route de Liège. |  |
| 04-19 | Liège | Camp | G2 | 12450, 23850 | `AAAAAA` | 0 | 5 ponts sur la Meuse, dépôts géants | aucune | Objectif final de la 6. Panzerarmee ; perte = défaite de campagne. |  |
| 04-20 | Huy | Pont | D3 | 7500, 20850 | `AAAAAA` | 0 | pont sur la Meuse | aucune | Objectif de Meuse assigné à Peiper. |  |

### Secteur 5 : Saint-Vith et Schnee Eifel

106e DI, 7e et 9e DB US contre LXVI. Armeekorps et Führer-Begleit-Brigade.

| N° | Lieu | Type | Case | x, y | Contrôle | Niv. | Cibles et repères | Force ennemie en jeu | Repère historique | Missions |
|---|---|---|---|---|---|---|---|---|---|---|
| 05-01 | Auw | Village | M5 | 24430, 16680 | `ACDDDD` | ★ | batterie d'artillerie US | 2 StuG III, 4 sections | Flanc nord de la 106e DI US. |  |
| 05-02 | Schönberg | Village | L5 | 23170, 16390 | `ACDDDD` | ★★ | pont sur l'Our | 3 StuG III, 4 sections, 1 PaK 40 | Fermeture de la tenaille le 17 déc. |  |
| 05-03 | Bleialf | Village | L6 | 23560, 14940 | `ACDDDD` | ★ | gare, carrefour | 2 StuG III, 4 sections | Mâchoire sud de l'encerclement. |  |
| 05-04 | ~Schnee Eifel | Hauteur | M6 | 24570, 15800 | `ACCDDD` | ★ | 8 casemates du Westwall | 4 sections, 2 Nebelwerfer | Les 422e et 423e RI US y capitulent le 19 déc. |  |
| 05-05 | Prüm | Camp | M6 | 25510, 14440 | `DDDDDD` | ★ | gare, dépôt, PC | 4 Flak 88, 8 camions, 5 sections | Base arrière de la 5. Panzerarmee. |  |
| 05-06 | Winterspelt | Village | L6 | 22460, 14550 | `ACDDDD` | ★ | carrefour | 2 StuG III, 4 sections | Attaqué par la 62. VGD, contre-attaque du CCB de la 9e DB US le 17 déc. |  |
| 05-07 | ~Steinebrück | Pont | L6 | 22130, 15290 | `ACDDDC` | ★ | pont sur l'Our | 1 StuG III, 3 sections, 1 PaK 40 | Pont défendu puis détruit les 17-18 déc. |  |
| 05-08 | Saint-Vith | Ville | K5 | 21040, 16360 | `ACCDDC` | ★★★★ | 6 routes, gare, hauteur du Prümerberg | 3 Tiger II, 3 StuG III, 3 Panzer IV, 8 sections | Nœud routier tenu par la 7e DB US jusqu'au 21 déc., repris le 23 janv. | M09 M37 |
| 05-09 | Recht | Village | J5 | 19600, 17810 | `ACDDDC` | ★★ | carrefour | 3 Jagdpanzer IV, 3 sections | Route nord de la 1. SS-Panzer. |  |
| 05-10 | ~Poteau | Carrefour | J5 | 18910, 17150 | `ACCDDC` | ★★ | carrefour, véhicules abandonnés du 14th Cavalry | 3 Jagdpanzer IV, 1 Panther, 3 sections | Carrefour repris par le CCA de la 7e DB US le 18 déc. | M10 |
| 05-11 | ~Rodt | Village | K5 | 20020, 16620 | `AACDDC` | ★★★ | route Saint-Vith-Vielsalm | 4 Panther, 2 Panzer IV, 3 sections | Percée de la Führer-Begleit-Brigade le 22 déc. |  |
| 05-12 | Crombach | Village | J6 | 19910, 15780 | `AACDDC` | ★ | carrefour | 2 StuG III, 4 sections, 2 PaK 40 | Ligne de repli du CCB de la 7e DB US. |  |
| 05-13 | ~Grufflange | Village | K6 | 20260, 15230 | `AACDDC` | ★ | bois, carrefour | 2 StuG III, 4 sections | Secteur du CCB de la 9e DB US. |  |
| 05-14 | ~Commanster | Village | J6 | 18530, 15740 | `AACDDC` | ★ | piste gelée de repli | 2 Panzer IV, 2 sections | Itinéraire du décrochage du 23 déc. |  |
| 05-15 | Beho | Village | J6 | 18800, 14740 | `AACDDC` | ★ | carrefour | 2 Panzer IV, 3 sections | Repli de la Task Force Lindsey. |  |
| 05-16 | Gouvy | Village | I7 | 17840, 13970 | `ACCDDC` | ★ | gare, dépôt de vivres | 1 StuG III, 4 sections | Gare et dépôt défendus par des éléments isolés puis la TF Jones. |  |
| 05-17 | Burg-Reuland | Village | K6 | 21050, 14140 | `ACDDDC` | ★ | château, carrefour | 1 StuG III, 3 sections | Flanc du 424th Infantry. |  |

### Secteur 6 : La Salm

82e Aéroportée contre 9. SS-Panzer et 62. VGD.

| N° | Lieu | Type | Case | x, y | Contrôle | Niv. | Cibles et repères | Force ennemie en jeu | Repère historique | Missions |
|---|---|---|---|---|---|---|---|---|---|---|
| 06-01 | Vielsalm | Ville | I5 | 17490, 16490 | `AACDCA` | ★★★ | 2 ponts sur la Salm (route et rail) | 3 Panzer IV, 2 Panther, 4 sections | Porte de sortie du saillant de Saint-Vith. |  |
| 06-02 | ~Salmchâteau | Pont | I6 | 17160, 15960 | `AACDCA` | ★★ | pont sur la Salm | 2 Panzer IV, 2 StuG III, 3 sections | Task Force Jones piégée dans la vallée le 23 déc. |  |
| 06-03 | Grand-Halleux | Pont | I5 | 17290, 17510 | `AAADCA` | ★ | pont sur la Salm | 1 StuG III, 3 sections | Front du 505th PIR. |  |
| 06-04 | Lierneux | Village | H5 | 15550, 16690 | `AAADCA` | ★ | carrefour | 2 Panzer IV, 3 sections, 1 PaK 40 | Zone évacuée par la 82e Aéroportée le 24 déc. |  |
| 06-05 | Bihain | Village | H6 | 15870, 15310 | `AACDCA` | ★ | crête, 1 barrage | 1 Panther, 1 StuG III, 3 sections | Repris en janvier par le VII Corps. |  |
| 06-06 | Cherain | Village | I7 | 16640, 13890 | `AACDDC` | ★ | carrefour | 2 Panther, 2 PaK 40, 3 sections | Verrou à l'est de Houffalize. |  |

### Secteur 7 : Entre Salm et Ourthe : Fraiture, Manhay, La Roche

3e DB, 7e DB, 75e DI US contre 2. SS-Panzer et 560. VGD.

| N° | Lieu | Type | Case | x, y | Contrôle | Niv. | Cibles et repères | Force ennemie en jeu | Repère historique | Missions |
|---|---|---|---|---|---|---|---|---|---|---|
| 07-01 | ~Baraque de Fraiture | Carrefour | H6 | 14540, 15650 | `AACDCA` | ★★★ | carrefour N15, 3 obusiers de 105 | 4 Panzer IV, 3 StuG III, 5 sections | « Parker's Crossroads », pris par la 2. SS-Panzer le 23 déc. | M11 |
| 07-02 | ~Regné | Village | H6 | 15280, 15800 | `AAACCA` | ★★ | carrefour | 3 Panzer IV, 3 sections | Repris par le 325th GIR et des Sherman le 25 déc. |  |
| 07-03 | ~Odeigne | Village | G6 | 13590, 15900 | `AACDCA` | ★★★ | zone de rassemblement | 3 Panther, 3 Panzer IV, 3 sections | Base de départ de la 2. SS-Panzer vers Manhay. |  |
| 07-04 | ~Malempré | Village | H5 | 14310, 16710 | `AAACCA` | ★ | carrefour | 2 Panther, 3 sections | La TF Brewster y perd ses chars de tête. |  |
| 07-05 | Manhay | Village | G5 | 13620, 16970 | `AAACCA` | ★★★ | carrefour N15 | 4 Panther, 2 Panzer IV, 4 sections | Pris dans la nuit de Noël, repris le 27 déc. à l'aube. | M12 |
| 07-06 | Grandmenil | Village | G5 | 12990, 16990 | `AAACAA` | ★★ | carrefour d'Erezée | 4 Panther, 3 sections | Repris le 26 déc. par la TF McGeorge. |  |
| 07-07 | Erezée | Village | F5 | 11500, 17100 | `AAACAA` | ★ | barrage routier | 2 Panther, 2 sections | Le bazooka du 289th Infantry y bloque une colonne le 25 déc. |  |
| 07-08 | ~Sadzot | Village | G5 | 12250, 16530 | `AAAACA` | ★ | 3 fermes | 2 Jagdpanzer IV, 2 PaK 40, 5 sections | « Sad Sack Affair », 28-29 déc. |  |
| 07-09 | ~Amonines | Village | F5 | 11570, 16190 | `AAACAA` | ★ | pont sur l'Aisne | 1 StuG III, 5 sections | TF Orr y repousse une série d'assauts le 24 déc. |  |
| 07-10 | Dochamps | Village | G6 | 12600, 15380 | `AACDCA` | ★ | route en lacets | 2 PaK 40, 1 StuG III, 4 sections | Bloque les TF Orr et Kane. |  |
| 07-11 | Samrée | Village | G6 | 12850, 14640 | `AACDCA` | ★★ | dépôt de carburant et de vivres | 3 Panzer IV, 2 PaK 40, 3 sections | Dépôt saisi par la 116. Panzer le 20 déc. | M35 |
| 07-12 | La Roche-en-Ardenne | Ville | F6 | 11770, 14010 | `AACDCA` | ★ | 2 ponts sur l'Ourthe, château | 2 Panther, 3 PaK 40, 5 sections | Libérée le 11 janv. par Américains et Britanniques. |  |

### Secteur 8 : L'Ourthe et Marche : Hotton, Verdenne

84e DI et 3e DB US contre 116. Panzer.

| N° | Lieu | Type | Case | x, y | Contrôle | Niv. | Cibles et repères | Force ennemie en jeu | Repère historique | Missions |
|---|---|---|---|---|---|---|---|---|---|---|
| 08-01 | Soy | Village | F5 | 10670, 16880 | `AACCAA` | ★★ | carrefour | 3 Panzer IV, 2 PaK 40, 3 sections | Route de secours de Hotton. |  |
| 08-02 | Hotton | Ville | E5 | 9670, 16290 | `AACCAA` | ★★★ | pont sur l'Ourthe, scierie | 3 Panther, 2 Panzer IV, 4 sections | Pont tenu par le génie US le 21 déc. | M13 |
| 08-03 | ~Beffe | Village | F6 | 10920, 15630 | `AACDCA` | ★ | barrage | 1 Panzer IV, 1 PaK 40, 3 sections | Limite d'avance de la TF Hogan. |  |
| 08-04 | ~Marcouray | Village | F6 | 10940, 14920 | `AACCCA` | ★ | village encerclé, zone de largage | 2 Panzer IV, 4 sections | La TF Hogan, à sec, s'exfiltre à pied le 25 déc. | M14 |
| 08-05 | Marche-en-Famenne | Ville | E6 | 8240, 15170 | `AACAAA` | ★ | carrefour N4, PC de la 84e DI US | 2 Panther, 3 half-tracks | Jamais prise ; charnière du front ouest. |  |
| 08-06 | ~Verdenne | Village | E6 | 9030, 15350 | `AAACAA` | ★★★ | château, bois au nord | 4 Panzer IV, 2 Panther, 5 sections | Poche de la 116. Panzer réduite du 24 au 26 déc. | M15 |
| 08-07 | Bande | Mémoire | E7 | 9390, 13600 | `AADDCA` | - | aucune (lieu de mémoire) | aucune | 34 civils assassinés le 24 déc. |  |
| 08-08 | Champlon | Carrefour | F7 | 10520, 12210 | `AADDCA` | ★ | carrefour N4 | 2 PaK 40, 1 StuG III, 3 sections | Croisement N4 vers Saint-Hubert et La Roche. |  |
| 08-09 | ~Ortheuville | Pont | F7 | 11880, 12290 | `AACDCA` | ★ | pont sur l'Ourthe occidentale | 1 Panzer IV, 2 half-tracks, 2 sections | Pont de la N4 saisi par la 2. Panzer les 20-21 déc. |  |
| 08-10 | Nassogne | Village | E7 | 8260, 12600 | `AADDCA` | ★ | carrefour | 1 StuG III, 3 sections | Arrière de Panzer-Lehr. |  |

### Secteur 9 : La pointe du saillant : Rochefort, Celles, Meuse

2e DB US et XXX Corps britannique contre 2. Panzer, Panzer-Lehr et 9. Panzer.

| N° | Lieu | Type | Case | x, y | Contrôle | Niv. | Cibles et repères | Force ennemie en jeu | Repère historique | Missions |
|---|---|---|---|---|---|---|---|---|---|---|
| 09-01 | Rochefort | Ville | D7 | 6350, 13310 | `AACDCA` | ★★★ | pont sur la Lomme, hôtel du Centre | 3 Panzer IV, 2 Panther, 5 sections | Prise par Panzer-Lehr les 23-24 déc. |  |
| 09-02 | Hargimont | Village | D6 | 7800, 14070 | `AACCAA` | ★ | château, carrefour | 2 Panzer IV, 2 half-tracks, 2 sections | Flanc sud de Marche. |  |
| 09-03 | ~Humain | Village | D6 | 7000, 14610 | `AACCAA` | ★★★ | château, église | 4 Panther, 2 Panzer IV, 4 sections | Change plusieurs fois de mains du 24 au 27 déc. | M16 |
| 09-04 | ~Havrenne | Village | D6 | 6580, 14060 | `AAACAA` | ★★ | crête, haies | 4 Panther, 3 sections | Trois contre-attaques repoussées le 26 déc. |  |
| 09-05 | Buissonville | Village | D6 | 6100, 14880 | `AACCAA` | ★ | ponceau, ferme fortifiée | 2 Panther, 2 PaK 40, 6 camions, 3 sections | Prise par le CCA de la 2e DB US le 24 déc. |  |
| 09-06 | Ciney | Camp | C5 | 5160, 16720 | `AAAAAA` | 0 | gare, PC de la 2e DB US | aucune | Base du CCB pour la bataille de Noël. |  |
| 09-07 | Leignon | Village | C6 | 5380, 15970 | `AAACAA` | ★ | carrefour | 2 half-tracks, 2 sections | Départ de la Task Force B. |  |
| 09-08 | ~Conneux | Hauteur | C6 | 4450, 15530 | `AAACAA` | ★★★ | bois de Mahenne, colonne en panne | 3 Panther, 3 Panzer IV, 8 camions, 4 sections | Poche du Kampfgruppe von Cochenhausen. |  |
| 09-09 | Celles | Village | B6 | 3790, 14970 | `AAACAA` | ★★ | carrefour du Pavillon ardennais | 3 Panther, 2 half-tracks, 3 sections | Point d'avance maximal de la 2. Panzer. | M17 |
| 09-10 | ~Foy-Notre-Dame | Village | B6 | 3420, 15480 | `AAACAA` | ★ | église, ferme | 2 Panther, 3 half-tracks, 2 sections | Avant-garde de reconnaissance détruite le 25 déc. |  |
| 09-11 | Dinant | Ville | B6 | 2350, 15710 | `AACAAA` | ★ | pont sur la Meuse, citadelle | 1 jeep allemande déguisée, 2 Panther | Pont gardé par le 3rd Royal Tank Regiment. | M18 |
| 09-12 | Namur | Camp | B4 | 2490, 19660 | `AAAAAA` | 0 | 2 ponts sur la Meuse, citadelle | aucune | Base arrière britannique. |  |
| 09-13 | Yvoir | Pont | B5 | 2110, 17210 | `AAAAAA` | 0 | pont sur la Meuse | aucune | Pont secondaire de la ligne de Meuse. |  |
| 09-14 | Givet | Pont | A7 | 1660, 13080 | `AAAAAA` | 0 | pont sur la Meuse, fort de Charlemont | aucune | Pont gardé par le 23rd Hussars. |  |
| 09-15 | Houyet | Pont | B7 | 3800, 13890 | `AAACAA` | ★ | pont sur la Lesse | 1 half-track, 2 sections | Itinéraire de repli des rescapés de la 2. Panzer. |  |
| 09-16 | Bure | Village | D8 | 6950, 11700 | `AADDCA` | ★★★ | église, crête de tir | 3 Panther, 2 Jagdpanzer IV, 4 sections, 1 PaK 40 | Combat du 13th Parachute Bn britannique, 3-5 janv. | M34 |
| 09-17 | Saint-Hubert | Ville | E8 | 8620, 10300 | `AADDCA` | ★ | basilique, carrefour | 1 StuG III, 4 sections, 2 PaK 40 | Forêt et routes piégées ; flanc ouest de Bastogne. |  |
| 09-18 | Libramont | Village | E10 | 8780, 7920 | `AAAAAA` | 0 | gare | aucune | Rassemblement du VIII Corps. |  |
| 09-19 | Neufchâteau | Camp | F10 | 10100, 6040 | `AAAAAA` | 0 | carrefour, PC du VIII Corps | aucune | Base sud-ouest vers Bastogne. |  |

### Secteur 10 : L'Our et la Clerve (Skyline Drive)

28e DI US contre XLVII. et LVIII. Panzerkorps.

| N° | Lieu | Type | Case | x, y | Contrôle | Niv. | Cibles et repères | Force ennemie en jeu | Repère historique | Missions |
|---|---|---|---|---|---|---|---|---|---|---|
| 10-01 | ~Ouren | Pont | K7 | 21090, 12740 | `ACDDDC` | ★★★ | 2 ponts sur l'Our | 4 Panther, 2 Panzer IV, 3 sections | 112th Infantry contre la 116. Panzer. |  |
| 10-02 | Lützkampen | Village | L7 | 22000, 12980 | `DDDDDD` | ★ | casemates, parc à chars | 4 casemates, 2 PaK 40, 3 sections | Base de départ de la 116. Panzer. |  |
| 10-03 | Weiswampach | Village | K7 | 20010, 12770 | `ACDDDC` | ★ | carrefour | 2 Panzer IV, 3 sections | Repli du 112th Infantry. |  |
| 10-04 | Troisvierges | Village | J7 | 18720, 12470 | `ACDDDC` | ★ | gare | 1 StuG III, 3 sections | Axe de Houffalize. |  |
| 10-05 | Marnach | Village | J8 | 19830, 10880 | `ACDDDC` | ★★ | carrefour du Skyline Drive | 3 Panzer IV, 3 half-tracks, 5 sections | Premier verrou de Clervaux. |  |
| 10-06 | Clervaux | Ville | J8 | 19160, 10930 | `ACDDDC` | ★★★ | château, 2 ponts sur la Clerve, gare | 4 Panzer IV, 2 StuG III, 5 sections | Chute le 17 déc., garnison du château rendue le 18. | M19 |
| 10-07 | Hosingen | Village | K9 | 20280, 9860 | `ACDDDC` | ★★ | château d'eau, carrefour | 3 Panzer IV, 4 sections | Compagnie K du 110th Infantry, reddition le 18 déc. | M20 |
| 10-08 | Dasburg | Pont | K8 | 21060, 10820 | `DDDDDD` | ★★ | pont lourd de 60 t sur l'Our | 3 Flak 88, 2 casemates, 6 camions | Point de passage de la 2. Panzer ; colonne en fuite bombardée le 22 janv. | M38 |
| 10-09 | Gemünd | Pont | K9 | 21610, 9200 | `DDDDDD` | ★★ | pont lourd de 60 t sur l'Our | 2 Flak 88, 2 casemates, 4 camions | Point de passage de Panzer-Lehr. |  |
| 10-10 | ~Weiler-lès-Putscheid | Village | K9 | 20640, 8660 | `ACDDDC` | ★ | 2 canons antichars | 1 StuG III, 4 sections | Compagnie I du 110th Infantry encerclée le 16 déc. |  |
| 10-11 | ~Consthum | Village | J9 | 19600, 8870 | `ACDDDC` | ★ | batterie d'artillerie | 2 Panzer IV, 4 sections | Tenu trois jours par le 3/110th Infantry. |  |
| 10-12 | Wiltz | Ville | I9 | 17760, 8720 | `ACCDDC` | ★★★ | château, pont, PC de la 28e DI US | 2 Panzer IV, 2 StuG III, 6 sections, 1 Flak 88 | Prise dans la nuit du 19 au 20 déc. |  |
| 10-13 | ~Allerborn | Carrefour | I8 | 17390, 10750 | `ACDDDC` | ★★★ | 2 barrages routiers | 4 Panther, 2 Panzer IV, 3 half-tracks | Barrages du CCR de la 9e DB US balayés le 18 déc. | M21 |

### Secteur 11 : Bastogne et Houffalize

101e Aéroportée, 10e, 9e, 6e et 11e DB US contre XLVII. Panzerkorps.

| N° | Lieu | Type | Case | x, y | Contrôle | Niv. | Cibles et repères | Force ennemie en jeu | Repère historique | Missions |
|---|---|---|---|---|---|---|---|---|---|---|
| 11-01 | Bastogne | Ville | H9 | 14140, 9640 | `AACCCA` | ★★★★ | 7 routes, caserne Heintz, gare, dépôt | vagues successives, voir M22 à M25 et M28 | 101e Aéroportée encerclée du 21 au 26 déc. |  |
| 11-02 | Noville | Village | H8 | 15020, 11480 | `AACDCA` | ★★★★ | église, carrefour N15 | 4 Panther, 5 Panzer IV, 4 sections | Team Desobry contre la 2. Panzer. | M22 |
| 11-03 | ~Foy | Village | H8 | 14640, 10810 | `AACDCA` | ★★★ | village, bois Jacques | 2 StuG III, 1 Panther, 4 sections, 1 Flak 88 | Repris définitivement à la mi-janvier. |  |
| 11-04 | ~Bizory | Village | H8 | 15030, 10270 | `AACCCA` | ★ | cote 510 | 2 StuG III, 4 sections | Secteur du 501st PIR. |  |
| 11-05 | Longvilly | Village | I8 | 16460, 10340 | `ACDDDC` | ★★★ | colonne embouteillée, grotte | 3 Panzer IV, 2 Flak 88, 3 sections | Embuscade du 19 déc. contre le CCR de la 9e DB et la Team Cherry. |  |
| 11-06 | ~Magéret | Village | H8 | 15750, 10120 | `AACDCA` | ★★★ | carrefour | 3 Panzer IV, 2 StuG III, 3 sections | Panzer-Lehr y coupe la route dans la nuit du 18 au 19. | M23 |
| 11-07 | ~Neffe | Village | H9 | 15060, 9650 | `AACDCA` | ★ | gare, château | 2 Panzer IV, 3 sections | PC de la Team Cherry incendié. |  |
| 11-08 | Wardin | Village | H9 | 15650, 9250 | `AACDCA` | ★★★ | village dans une cuvette | 3 Tiger II, 2 Panzer IV, 3 sections | 15 Sherman perdus face aux Tiger II le 2 janv. | M32 |
| 11-09 | ~Marvie | Village | H9 | 14640, 9190 | `AACCAA` | ★★ | colline 500 | 4 Panzer IV, 3 half-tracks, 3 sections | Team O'Hara et 327th GIR. | M24 |
| 11-10 | ~Lutrebois | Village | H9 | 14610, 8390 | `AADDCA` | ★★★★ | bois, crête | 6 Panzer IV, 2 Panther, 4 sections | Attaque de flanc sur le corridor le 30 déc. | M31 |
| 11-11 | ~Villers-la-Bonne-Eau | Village | H10 | 14470, 7580 | `AADDCA` | ★ | village en ruine | 2 Panzer IV, 4 sections | Deux compagnies de la 35e DI US perdues fin décembre. |  |
| 11-12 | ~Senonchamps | Village | G9 | 13220, 9570 | `AACAAA` | ★ | batterie de 105 mm | 2 Panzer IV, 3 sections | Team Browne couvre l'ouest. |  |
| 11-13 | ~Mande-Saint-Étienne | Village | G8 | 12870, 10170 | `AACDCA` | ★ | carrefour N4 | 2 StuG III, 3 sections | Limite ouest du périmètre. |  |
| 11-14 | ~Hemroulle | Village | G8 | 13650, 10230 | `AAACAA` | ★★★ | PC du 502nd PIR, zone de largage | 5 Panzer IV, 3 sections | Percée du matin de Noël détruite. | M25 |
| 11-15 | ~Champs | Village | G8 | 13280, 10730 | `AAACCA` | ★★ | château de Rolley, bois | 4 Panzer IV, 4 sections | Assaut du 25 déc. avant l'aube. |  |
| 11-16 | Longchamps | Village | G8 | 13650, 11230 | `AACCCA` | ★★ | crête | 3 StuG III, 4 sections | Combats de janvier contre la 9. SS-Panzer. |  |
| 11-17 | Flamierge | Village | F8 | 11990, 10540 | `AACDCA` | ★★ | crête dénudée | 2 Panzer IV, 2 StuG III, 3 sections | 17e Aéroportée US, 7 janv. |  |
| 11-18 | Bertogne | Village | G8 | 13220, 12000 | `AADDCA` | ★ | carrefour | 2 StuG III, 2 PaK 40, 3 sections | Axe vers La Roche. |  |
| 11-19 | ~Chenogne | Village | G9 | 12150, 9220 | `AADDCA` | ★★★ | village, bois | 3 Panther, 2 StuG III, 3 sections | 11e DB US contre la Führer-Begleit-Brigade ; prisonniers allemands exécutés le 1er janv. | M33 |
| 11-20 | Sibret | Village | G9 | 12510, 8660 | `AACDCA` | ★ | gare, route de Neufchâteau | 2 StuG III, 4 sections, 1 PaK 40 | Repris fin décembre par le CCA de la 9e DB US. |  |
| 11-21 | Tillet | Village | F9 | 10890, 9840 | `AADDCA` | ★★ | crête, bois | 2 Panzer IV, 2 StuG III, 4 sections | 87e DI US contre la Führer-Begleit-Brigade, début janvier. |  |
| 11-22 | ~Moircy | Village | F9 | 10010, 9380 | `AADDCA` | ★ | carrefour | 2 Panzer IV, 3 sections | Premier combat de la 87e DI US, 30 déc. |  |
| 11-23 | Houffalize | Ville | H7 | 15390, 12950 | `AADDDC` | ★★ | 2 ponts sur l'Ourthe orientale | 2 Panther, 2 Flak 88, 4 sections | Jonction des 1re et 3e Armées US le 16 janv. | M36 |

### Secteur 12 : Le corridor de secours

4e DB US contre 5. Fallschirmjäger.

| N° | Lieu | Type | Case | x, y | Contrôle | Niv. | Cibles et repères | Force ennemie en jeu | Repère historique | Missions |
|---|---|---|---|---|---|---|---|---|---|---|
| 12-01 | Arlon | Camp | H12 | 15860, 2580 | `AAAAAA` | 0 | PC du III Corps, dépôt | aucune | Base de départ de la 4e DB US. |  |
| 12-02 | Martelange | Pont | H11 | 14440, 5120 | `AACCAA` | ★ | pont sur la Sûre | 2 PaK 40, 3 sections | Pont détruit ; retarde le CCA de la 4e DB US. |  |
| 12-03 | ~Warnach | Village | H11 | 14270, 5970 | `AADCAA` | ★★ | village fortifié | 3 StuG III, 5 sections | Pris rue par rue le 24 déc. | M26 |
| 12-04 | ~Bigonville | Village | H11 | 15540, 5730 | `AADCAA` | ★ | village, bois de Flatzbour | 1 Panther, 1 StuG III, 5 sections | Pris par le CCR de la 4e DB US le 24 déc. |  |
| 12-05 | ~Chaumont | Village | G10 | 13270, 7130 | `AACCAA` | ★★★ | village en cuvette | 5 StuG III, 4 sections | 11 Sherman perdus le 23 déc. | M27 |
| 12-06 | ~Clochimont | Carrefour | G10 | 13100, 7930 | `AADCAA` | ★ | carrefour, crête | 2 PaK 40, 3 sections | Dernier bond avant Assenois. |  |
| 12-07 | ~Assenois | Village | G9 | 13630, 8680 | `AADCAA` | ★ | église, champ de mines | 2 PaK 40, 1 Flak 88, 4 sections | Percée du 37th Tank Bn le 26 déc. | M28 |
| 12-08 | Harlange | Village | H10 | 15480, 7610 | `AADDCA` | ★ | poche boisée | 2 Panzer IV, 5 sections | Poche réduite vers le 9-11 janv. |  |

### Secteur 13 : La Sûre et le nord du Luxembourg

80e, 26e et 5e DI US contre 7. Armee.

| N° | Lieu | Type | Case | x, y | Contrôle | Niv. | Cibles et repères | Force ennemie en jeu | Repère historique | Missions |
|---|---|---|---|---|---|---|---|---|---|---|
| 13-01 | ~Arsdorf | Village | I11 | 16360, 5920 | `AACCAA` | ★ | carrefour | 2 Panther, 3 sections | 26e DI US contre la Führer-Grenadier-Brigade. |  |
| 13-02 | Eschdorf | Village | I10 | 17680, 6580 | `AADCAA` | ★★ | crête | 2 Panther, 2 StuG III, 4 sections | TF Hamilton, 24-26 déc. |  |
| 13-03 | Heiderscheid | Village | J10 | 18560, 6660 | `AACCAA` | ★★★ | carrefour | 4 Panzer IV, 3 StuG III, 4 sections | 319th Infantry et 702nd Tank Bn. | M29 |
| 13-04 | Esch-sur-Sûre | Pont | I10 | 17740, 7370 | `AADCAA` | ★ | pont, tunnel | 1 PaK 40, 3 sections | Tête de pont sur la Sûre. |  |
| 13-05 | Bourscheid | Hauteur | J10 | 19870, 7260 | `AADDDC` | ★ | château, observatoire | 2 PaK 40, 1 Nebelwerfer, 3 sections | Observatoire allemand. |  |
| 13-06 | Mertzig | Village | J11 | 18910, 5340 | `AACAAA` | ★ | route N15 | 1 StuG III, 3 sections | Colonne surprise par le 319th Infantry. |  |
| 13-07 | Ettelbruck | Ville | K11 | 20430, 5710 | `AACCAA` | ★ | pont sur la Sûre (route de Diekirch), gare | 2 StuG III, 4 sections, 2 PaK 40 | Reprise à Noël par la 80e DI US. |  |
| 13-08 | Diekirch | Ville | K10 | 21260, 6290 | `ACDDDC` | ★★ | pont sur la Sûre | 2 StuG III, 4 sections, 1 Flak 88 | Franchissement de la Sûre le 18 janv. |  |
| 13-09 | ~Fouhren | Village | K10 | 21900, 7370 | `ACDDDC` | ★ | ferme | 1 StuG III, 3 sections | Compagnie E du 109th Infantry encerclée. |  |
| 13-10 | Vianden | Ville | L9 | 22200, 8050 | `ADDDDD` | ★★ | château, pont sur l'Our | 1 Flak 88, 3 sections, 2 casemates | Reste allemande jusqu'en février. |  |
| 13-11 | Luxembourg | Camp | K13 | 21000, 1390 | `AAAAAA` | 0 | QG du 12e Groupe d'armées | aucune | QG de Bradley ; base sud. |  |
| 13-12 | Bitburg | Camp | N9 | 26340, 8690 | `DDDDDD` | ★ | gare, dépôt, PC | 4 Flak 88, 8 camions, 4 sections | Base arrière de la 7. Armee. |  |

### Secteur 14 : Echternach et la Petite Suisse

4e DI, 9e et 10e DB US contre 212. et 276. VGD.

| N° | Lieu | Type | Case | x, y | Contrôle | Niv. | Cibles et repères | Force ennemie en jeu | Repère historique | Missions |
|---|---|---|---|---|---|---|---|---|---|---|
| 14-01 | Wallendorf | Pont | L10 | 23230, 6780 | `DDDDDD` | ★★ | pont sur la Sûre | 2 casemates, 1 Flak 88, 2 sections | Point de passage de la 276. VGD. |  |
| 14-02 | Beaufort | Village | L11 | 23130, 5810 | `ACDCAA` | ★ | château | 1 StuG III, 4 sections | 60th AIB de la 9e DB US. |  |
| 14-03 | Waldbillig | Village | L11 | 22840, 4770 | `AACCAA` | ★ | carrefour | 1 StuG III, 3 sections | Charnière de la 9e DB US. |  |
| 14-04 | ~Müllerthal | Hauteur | L11 | 23380, 4460 | `ACCAAA` | ★ | gorge de la Schwarze Ernz | 1 PaK 40, 4 sections | TF Chamberlain et TF Luckett. |  |
| 14-05 | Consdorf | Village | L11 | 23990, 4250 | `AACAAA` | ★ | PC de bataillon | 3 sections | Défense improvisée par le major Gorn. |  |
| 14-06 | Berdorf | Village | M11 | 24140, 5480 | `ACCCAA` | ★ | Parc Hôtel, ferme Birkelt | 1 StuG III, 5 sections, 1 Nebelwerfer | Une soixantaine d'hommes tiennent le Parc Hôtel. | M30 |
| 14-07 | ~Lauterborn | Village | M11 | 24720, 4730 | `ACCAAA` | ★ | moulin | 1 StuG III, 3 sections | TF Riley y passe le 18 déc. |  |
| 14-08 | Echternach | Ville | M11 | 25310, 5290 | `ACDCAA` | ★ | manufacture de chapeaux, abbaye, pont | 2 StuG III, 5 sections | La compagnie E du 12th Infantry capitule le 20 déc. |  |
| 14-09 | ~Osweiler | Village | M11 | 25710, 4510 | `ACCAAA` | ★ | bois sud | 1 StuG III, 4 sections | 22nd Infantry et 19th Tank Bn. |  |
| 14-10 | ~Dickweiler | Village | N11 | 26310, 4100 | `ACCAAA` | ★ | village-hérisson | 4 sections | 3/12th Infantry, extrême sud du front. |  |

**Lieux de mémoire.** Baugnez, Wereth et Bande sont des lieux d'assassinats de prisonniers ou de civils. Ils figurent sur la carte, sans ennemi, sans objectif et sans score. Le jeu affiche une courte notice quand le joueur s'arrête. D'autres crimes ont été commis à Stavelot, Honsfeld et Chenogne ; une notice suffit aussi pour ces lieux.

## 9. Ponts

Le JSON contient les 86 ponts. Voici ceux qui portent un enjeu.

| Pont | Rivière | Case | x, y | État historique | Enjeu en jeu |
|---|---|---|---|---|---|
| Dinant | Meuse | B6 | 2137, 15701 | Intact, gardé par le 3rd RTR | Si l’ennemi le franchit : défaite |
| Givet | Meuse | A7 | 1457, 13057 | Intact, gardé par le 23rd Hussars | Si l’ennemi le franchit : défaite |
| Namur | Meuse | B4 | 2721, 19477 | Intact, gardé par le 2nd Fife and Forfar Yeomanry | Si l’ennemi le franchit : défaite |
| Huy | Meuse | D3 | 7479, 21065 | Intact | Si l’ennemi le franchit : défaite |
| Yvoir | Meuse | A5 | 1923, 17222 | Intact | Si l’ennemi le franchit : défaite |
| Stavelot | Amblève | I4 | 17948, 19388 | Pris le 18 déc., détruit dans la nuit du 19 au 20 | M05 |
| Trois-Ponts | Salm | I4 | 16787, 18772 | Détruit par le génie US le 18 déc. | Dévie l’axe Peiper |
| Petit-Coo | Amblève | I4 | 16688, 19513 | Disputé | M07 |
| Cheneux | Amblève | I4 | 16064, 19655 | Pris par Peiper le 18, repris le 21 | M07 |
| Ligneuville | Amblève | J4 | 19907, 18611 | Intact | M04 |
| Aywaille | Amblève | G3 | 13545, 20953 | Intact | Verrou de Liège |
| Pont de Neufmoulin | Lienne | H4 | 14271, 19044 | Détruit le 18 déc. | Arrêt de l’axe Peiper |
| Malmedy | Warche | J3 | 19269, 20499 | Miné, intact | M08 |
| Grand-Halleux | Salm | I5 | 17157, 17442 | Détruit par les Américains | Ligne de la Salm |
| Vielsalm | Salm | I5 | 17282, 16535 | Partiellement détruit dans la nuit du 23 au 24 | M10 |
| Salmchâteau | Salm | I6 | 17019, 15889 | Disputé le 23 | M10 |
| Schönberg | Our | L5 | 23227, 16174 | Pris intact le 17 déc. | Ferme la poche du Schnee Eifel |
| Steinebrück | Our | L6 | 22212, 15104 | Détruit vers le 18 déc. | Retarde la 62. VGD |
| Ouren | Our | K7 | 21269, 12790 | Pris le 17 déc. | Axe de la 116. Panzer |
| Dasburg | Our | K8 | 20913, 10830 | Pont lourd allemand, 16 déc. | M38 |
| Gemünd | Our | K9 | 21442, 9281 | Pont lourd allemand, 16 déc. | M20 |
| Vianden | Our | L9 | 22323, 8069 | Passerelle allemande | Axe du 5. Fallschirmjäger |
| Wallendorf | Our | L10 | 23119, 6740 | Pont allemand | Axe de la 276. VGD |
| Echternach | Sûre | M11 | 25437, 5489 | Ancien pont détruit, passage de fortune | M30 |
| Diekirch | Sûre | K10 | 21513, 6223 | Détruit au repli | Franchissement du 18 janv. |
| Esch-sur-Sûre | Sûre | I10 | 17743, 7510 | Détruit, pont Bailey fin décembre | M29 |
| Martelange | Sûre | H11 | 14400, 5320 | Détruit | M26 |
| Bigonville | Sûre | H11 | 15524, 5937 | Intact | M26 |
| Hotton | Ourthe | E5 | 9767, 16345 | Intact, tenu par le génie | M13 |
| La Roche-en-Ardenne | Ourthe | F7 | 11704, 13916 | Détruit, passage de fortune | M35 |
| Ortheuville | Ourthe occidentale | F7 | 11768, 12280 | Pris vers le 21 déc. | Axe de la 2. Panzer |
| Houffalize | Ourthe orientale | H7 | 15374, 12774 | Détruit | M36 |
| Clervaux | Clerve | J8 | 19015, 10909 | Pris le 17 déc. | M19 |
| Wiltz | Wiltz | I9 | 17777, 8558 | Détruit au repli | Secteur 10 |
| Houyet | Lesse | B6 | 3780, 14105 | Intact | Fuite de la 2. Panzer, M17 |
| Rochefort | Lomme | D7 | 6454, 13051 | Disputé | Secteur 9 |

Résistance : 4 coups explosifs de 105 mm ou une charge du génie (60 s à l’arrêt). Un pont détruit ouvre un gué à 400 m, limité à 8 km/h, sauf sur la Meuse et la Moselle.

## 10. Missions

Chaque mission donne la base de ravitaillement, les forces historiques, les forces en jeu et la position exacte des groupes. Les coordonnées ont été contrôlées : aucun groupe n'est placé dans une rivière.

### Vue d’ensemble

| N° | Mission | Dates | Lieu | Case | Base | Blindés ennemis |
|---|---|---|---|---|---|---|
| M01 | Le verrou de Monschau | 16-18 déc. 1944 | Höfen | L2 | Monschau | 4 |
| M02 | Les villages jumeaux | 17-19 déc. 1944 | Krinkelt-Rocherath | L3 | Elsenborn | 8 |
| M03 | Dom Bütgenbach | 19-22 déc. 1944 | Dom Bütgenbach | L4 | Bütgenbach | 10 |
| M04 | Accrochage à Ligneuville | 17 déc. 1944 | Ligneuville | J4 | Recht | 5 |
| M05 | Stavelot et le dépôt d'essence | 18-19 déc. 1944 | Stavelot | I4 | Francorchamps | 5 |
| M06 | La gare de Stoumont | 19 déc. 1944 | Gare de Stoumont | H3 | Aywaille | 3 |
| M07 | Le chaudron de La Gleize | 22-24 déc. 1944 | La Gleize | I4 | Francorchamps | 11 |
| M08 | Les faux M10 de Malmedy | 21 déc. 1944 | Malmedy | J3 | Malmedy | 8 |
| M09 | Le fer à cheval de Saint-Vith | 17-21 déc. 1944 | Saint-Vith | K5 | Vielsalm | 9 |
| M10 | Poteau et le pont de Vielsalm | 18-23 déc. 1944 | Poteau | J5 | Vielsalm | 6 |
| M11 | Parker's Crossroads | 23 déc. 1944 | Baraque de Fraiture | H6 | Manhay | 7 |
| M12 | Noël à Manhay | 24-27 déc. 1944 | Manhay | G5 | Erezée | 10 |
| M13 | Le pont de Hotton | 21 déc. 1944 | Hotton | E5 | Marche-en-Famenne | 5 |
| M14 | Ravitailler la Task Force Hogan | 21-25 déc. 1944 | Marcouray | F6 | Soy | 2 |
| M15 | La poche de Verdenne | 24-26 déc. 1944 | Verdenne | E6 | Marche-en-Famenne | 9 |
| M16 | Buissonville, Humain, Havrenne | 24-27 déc. 1944 | Humain | D6 | Ciney | 10 |
| M17 | L'arrêt devant la Meuse | 25-26 déc. 1944 | Celles | B6 | Ciney | 11 |
| M18 | Un Firefly à Dinant | 23-24 déc. 1944 | Dinant | B6 | Dinant | 2 |
| M19 | Clervaux doit tenir | 16-18 déc. 1944 | Clervaux | J8 | Allerborn | 6 |
| M20 | Skyline Drive | 16-18 déc. 1944 | Hosingen | K9 | Consthum | 6 |
| M21 | Les barrages de la N12 | 18-19 déc. 1944 | Allerborn | I8 | Longvilly | 6 |
| M22 | Team Desobry à Noville | 19-20 déc. 1944 | Noville | H8 | Bastogne | 11 |
| M23 | Magéret et Neffe | 18-20 déc. 1944 | Magéret | H8 | Bastogne | 7 |
| M24 | Marvie et la colline 500 | 20-24 déc. 1944 | Marvie | H9 | Bastogne | 10 |
| M25 | Noël à Champs et Hemroulle | 25 déc. 1944 | Hemroulle | G8 | Bastogne | 9 |
| M26 | Le corridor de la 4e DB | 22-24 déc. 1944 | Warnach | H11 | Arlon | 5 |
| M27 | Le piège de Chaumont | 23-25 déc. 1944 | Chaumont | G10 | Neufchâteau | 5 |
| M28 | Cobra King : la percée d'Assenois | 26 déc. 1944 | Assenois | G9 | Neufchâteau | 0 |
| M29 | La Sûre gelée | 22-26 déc. 1944 | Heiderscheid | J10 | Ettelbruck | 11 |
| M30 | La Petite Suisse | 16-20 déc. 1944 | Berdorf | M11 | Consdorf | 3 |
| M31 | L'embuscade de Lutrebois | 30 déc. 1944 | Lutrebois | H9 | Assenois | 8 |
| M32 | Les Tiger de Wardin | 2-4 janv. 1945 | Wardin | H9 | Bastogne | 8 |
| M33 | Baptême du feu à Chenogne | 30 déc. 1944 - 2 janv. 1945 | Chenogne | G9 | Neufchâteau | 7 |
| M34 | Bure, avec les Britanniques | 3-5 janv. 1945 | Bure | D8 | Rochefort | 5 |
| M35 | Remontée vers La Roche | 3-11 janv. 1945 | Samrée | G6 | Erezée | 6 |
| M36 | Jonction à Houffalize | 13-16 janv. 1945 | Houffalize | H7 | Noville | 4 |
| M37 | Retour à Saint-Vith | 20-23 janv. 1945 | Saint-Vith | K5 | Malmedy | 6 |
| M38 | L'embouteillage de Dasburg | 22-28 janv. 1945 | Dasburg | K8 | Clervaux | 3 |

### M01. Le verrou de Monschau

**16-18 déc. 1944** · Höfen, case L2 (22810, 22820) · base : Monschau, case L2

- **Objectif :** Tenir Höfen pendant 3 vagues (12 min).
- **Victoire :** 6 blindés détruits et drapeau de Höfen conservé.
- **Échec :** Drapeau de Höfen capturé pendant plus de 60 s.
- **Joueur :** 2 M4A3(75)W, 1 jeep, batterie de 105 mm
- **Conditions :** Nuit puis brouillard, visibilité 500 m
- **Alliés, historique :** 3e bataillon du 395th Infantry, 38th Cavalry Squadron, 612th TD Bn
- **Allemands, historique :** 326. Volksgrenadier-Division, une dizaine de chars ou canons d'assaut le 18 déc.

| Camp | Nombre | Unité | Autour de | Case | x, y | Rôle |
|---|---|---|---|---|---|---|
| Allemand | 4 | StuG III | Höfen | L2 | 23710, 22740 | vague 2, débouche du bois |
| Allemand | 3 | half-track | Höfen | L2 | 23750, 23160 | vague 1 |
| Allemand | 6 | section | Höfen | L2 | 23510, 22880 | vagues 1 à 3 |
| Allié | 2 | canon 3 pouces | Höfen | L2 | 22960, 22790 | fixe |
| Allié | 4 | section | Höfen | L2 | 22930, 22840 | tranchées |

### M02. Les villages jumeaux

**17-19 déc. 1944** · Krinkelt-Rocherath, case L3 (23750, 20370) · base : Elsenborn, case L3

- **Objectif :** Bloquer les Panther dans les rues, puis couvrir le repli vers la crête d'Elsenborn.
- **Victoire :** 8 blindés détruits, puis 2 Sherman au moins rentrés à Elsenborn.
- **Échec :** Moins de 2 Sherman, ou crête d'Elsenborn perdue.
- **Joueur :** 3 M4A3(75)W, 1 jeep, 2 batteries de 105 mm
- **Conditions :** Brouillard et neige fondue, visibilité 400 m ; tirs de flanc à moins de 200 m
- **Alliés, historique :** 2e et 99e DI US, 741st Tank Bn, 644th TD Bn
- **Allemands, historique :** 277. VGD puis 12. SS-Panzer-Division « Hitlerjugend »

| Camp | Nombre | Unité | Autour de | Case | x, y | Rôle |
|---|---|---|---|---|---|---|
| Allemand | 5 | Panther | Krinkelt-Rocherath | M3 | 24400, 20650 | entre par la route de Lausdell |
| Allemand | 3 | Jagdpanzer IV | Krinkelt-Rocherath | M3 | 24310, 20160 | embuscade en lisière |
| Allemand | 6 | section | Krinkelt-Rocherath | M3 | 24240, 20460 | Panzerfaust, nettoyage maison par maison |
| Allié | 2 | M10 | Krinkelt-Rocherath | L3 | 23600, 20370 | embuscade près de l'église |
| Allié | 2 | canon 57 mm | Krinkelt-Rocherath | L3 | 23880, 20520 | carrefour de Lausdell |
| Allié | 5 | section | Krinkelt-Rocherath | L3 | 23750, 20420 | garnison |

### M03. Dom Bütgenbach

**19-22 déc. 1944** · Dom Bütgenbach, case L4 (22470, 19790) · base : Bütgenbach, case K3

- **Objectif :** Repousser 4 assauts sur le manoir.
- **Victoire :** 12 blindés détruits, manoir intact.
- **Échec :** Manoir détruit ou 6 blindés passés vers Bütgenbach.
- **Joueur :** 2 M4A3(75)W, 1 M4(105), 3 batteries d'artillerie
- **Conditions :** Nuit et brouillard ; artillerie alliée très forte (rechargement 30 s)
- **Alliés, historique :** 26th Infantry (1re DI US), 634th et 613th TD Bn, 33rd FA Bn
- **Allemands, historique :** 12. SS-Panzer, 12. VGD

| Camp | Nombre | Unité | Autour de | Case | x, y | Rôle |
|---|---|---|---|---|---|---|
| Allemand | 5 | Panzer IV | Dom Bütgenbach | L4 | 23330, 19540 | vagues 1 et 3 |
| Allemand | 3 | Jagdpanzer IV | Dom Bütgenbach | L4 | 22870, 19100 | vague 2 |
| Allemand | 2 | Jagdpanther | Dom Bütgenbach | L4 | 23290, 19220 | vague 4 |
| Allemand | 6 | section | Dom Bütgenbach | L4 | 22860, 19560 | toutes les vagues |
| Allié | 3 | canon 57 mm | Dom Bütgenbach | L4 | 22560, 19710 | fixe |
| Allié | 2 | M36 | Dom Bütgenbach | L4 | 22340, 19860 | réserve |

### M04. Accrochage à Ligneuville

**17 déc. 1944** · Ligneuville, case J4 (19720, 18970) · base : Recht, case J5

- **Objectif :** Retarder Peiper 6 min puis décrocher par Recht vers Saint-Vith.
- **Victoire :** Char de commandement Panther détruit, 1 Sherman exfiltré.
- **Échec :** Les 2 Sherman perdus avant 6 min.
- **Joueur :** 2 M4A3(75)W immobiles au départ (réparation 90 s), 1 jeep
- **Conditions :** Après-midi couvert, visibilité 900 m
- **Alliés, historique :** Trains du CCB de la 9e DB US, quelques Sherman et M10 en réparation
- **Allemands, historique :** Avant-garde du Kampfgruppe Peiper

| Camp | Nombre | Unité | Autour de | Case | x, y | Rôle |
|---|---|---|---|---|---|---|
| Allemand | 3 | Panther | Ligneuville | K4 | 20170, 19750 | colonne de tête sur la route de Baugnez |
| Allemand | 2 | Panzer IV | Ligneuville | K4 | 20160, 19920 | suivent |
| Allemand | 3 | half-track | Ligneuville | K4 | 20260, 19990 | suivent |
| Allié | 1 | M10 | Ligneuville | J4 | 19720, 18870 | immobile |

### M05. Stavelot et le dépôt d'essence

**18-19 déc. 1944** · Stavelot, case I4 (17750, 19430) · base : Francorchamps, case J3

- **Objectif :** Interdire le dépôt de Francorchamps, reprendre la place, détruire le pont.
- **Victoire :** Pont de Stavelot détruit et au moins 8 îlots de carburant sur 12 intacts.
- **Échec :** 5 îlots perdus.
- **Joueur :** 3 M4A3(75)W, 2 jeeps, 1 batterie de 155 mm
- **Conditions :** Brume, visibilité 700 m ; éclaircies pour l'aviation
- **Alliés, historique :** 117th Infantry (30e DI US), 743rd Tank Bn, 823rd TD Bn, 526th AIB
- **Allemands, historique :** Queue du Kampfgruppe Peiper, SS-Panzer-Abteilung 501 (Tiger II)

| Camp | Nombre | Unité | Autour de | Case | x, y | Rôle |
|---|---|---|---|---|---|---|
| Allemand | 2 | Tiger II | Stavelot | I4 | 17810, 19090 | en appui, rive sud |
| Allemand | 3 | Panther | Stavelot | I4 | 17360, 19360 | sur la route de Trois-Ponts |
| Allemand | 4 | section | Stavelot | I4 | 17800, 19200 | tête de pont |
| Allemand | 2 | half-track | Dépôt de Francorchamps | I4 | 17830, 19760 | reconnaissance vers le dépôt |
| Allié | 12 | îlot de carburant | Dépôt de Francorchamps | I3 | 17920, 20330 | cible à protéger |
| Allié | 2 | M10 | Stavelot | I4 | 17660, 19660 | appui |

### M06. La gare de Stoumont

**19 déc. 1944** · Gare de Stoumont, case H3 (14860, 20020) · base : Aywaille, case G3

- **Objectif :** Arrêter la colonne sur la route étroite, entre rivière et bois.
- **Victoire :** 3 Panther détruits ou route bloquée par une épave.
- **Échec :** Un blindé allemand passé vers Aywaille.
- **Joueur :** 2 M4A3(75)W, 1 M36, 1 jeep
- **Conditions :** Brouillard épais, visibilité 250 m ; combat à bout portant
- **Alliés, historique :** 119th Infantry (30e DI US), compagnie C du 740th Tank Bn
- **Allemands, historique :** Kampfgruppe Peiper, pointe de Panther

| Camp | Nombre | Unité | Autour de | Case | x, y | Rôle |
|---|---|---|---|---|---|---|
| Allemand | 3 | Panther | Gare de Stoumont | H4 | 15280, 19850 | en colonne, à 60 m d'intervalle |
| Allemand | 2 | half-track | Gare de Stoumont | H4 | 15370, 19780 | suivent, encore dans Stoumont |
| Allemand | 2 | section | Gare de Stoumont | H4 | 15200, 19930 | flancs |
| Allié | 3 | section | Gare de Stoumont | H3 | 14760, 20050 | barrage |

### M07. Le chaudron de La Gleize

**22-24 déc. 1944** · La Gleize, case I4 (16280, 19960) · base : Francorchamps, case J3

- **Objectif :** Réduire la poche sur trois axes : Stoumont, Borgoumont, Coo.
- **Victoire :** Drapeau de La Gleize capturé, 8 blindés détruits ou abandonnés.
- **Échec :** 3 Sherman perdus.
- **Joueur :** 4 M4A3(75)W, 1 jeep, 2 batteries de 155 mm
- **Conditions :** Froid clair à partir du 23 déc., visibilité 1500 m
- **Alliés, historique :** TF Harrison, TF McGeorge et TF Lovelady (3e DB US), 740th Tank Bn, 155 mm automoteurs
- **Allemands, historique :** Restes du Kampfgruppe Peiper, à court d'essence

| Camp | Nombre | Unité | Autour de | Case | x, y | Rôle |
|---|---|---|---|---|---|---|
| Allemand | 4 | Tiger II | La Gleize | I4 | 16500, 19840 | statiques, sans carburant |
| Allemand | 4 | Panther | La Gleize | I4 | 16000, 19860 | statiques, arc ouest |
| Allemand | 3 | Panzer IV | La Gleize | I3 | 16330, 20260 | mobiles, contre-attaque |
| Allemand | 5 | section | La Gleize | I3 | 16280, 20040 | maisons |
| Allemand | 2 | Flak automotrice | La Gleize | I4 | 16170, 19750 | appui |
| Allié | 1 | M12 155 mm | Stoumont | H3 | 15690, 20030 | tir direct sur ordre |

### M08. Les faux M10 de Malmedy

**21 déc. 1944** · Malmedy, case J3 (19240, 20370) · base : Malmedy, case J3

- **Objectif :** Identifier les faux M10 avant qu'ils traversent la ville et atteignent le pont de la Warche, au nord.
- **Victoire :** 5 Panther maquillés détruits, 0 tir ami.
- **Échec :** 2 tirs sur de vrais alliés, ou pont franchi.
- **Joueur :** 2 M4A3(75)W, 1 jeep, 2 batteries de 105 mm
- **Conditions :** Nuit, fusées éclairantes, puis brouillard
- **Alliés, historique :** 120th Infantry (30e DI US), 99th Infantry Bn, 291st Engineers, 823rd TD Bn
- **Allemands, historique :** Panzerbrigade 150 (Skorzeny), 5 Panther maquillés en M10, StuG peints aux couleurs américaines

| Camp | Nombre | Unité | Autour de | Case | x, y | Rôle |
|---|---|---|---|---|---|---|
| Allemand | 5 | Panther maquillé (Ersatz M10) | Malmedy | J4 | 18530, 19770 | 2 par la route de Ligneuville, 3 vers le pont |
| Allemand | 3 | StuG III | Malmedy | J4 | 19090, 19530 | marquages américains |
| Allemand | 4 | section | Malmedy | J4 | 18890, 19760 | infanterie |
| Allié | 2 | M10 | Malmedy | J3 | 18970, 20150 | vrais M10, à ne pas toucher |
| Allié | 1 | mines | Malmedy | J4 | 18950, 19960 | champ de mines sur la route |

### M09. Le fer à cheval de Saint-Vith

**17-21 déc. 1944** · Saint-Vith, case K5 (21040, 16360) · base : Vielsalm, case I5

- **Objectif :** Tenir 5 jours simulés (5 vagues), puis se replier sur Rodt.
- **Victoire :** 15 blindés détruits et repli de 2 Sherman après la vague 5.
- **Échec :** Ville perdue avant la vague 4.
- **Joueur :** 4 M4A3(76)W, 2 jeeps, 2 batteries de 105 mm
- **Conditions :** Brouillard, boue ; nuit pour la vague 5
- **Alliés, historique :** CCB de la 7e DB US (Clarke), CCB de la 9e DB US (Hoge), 424th et 112th Infantry
- **Allemands, historique :** 18. et 62. VGD, Führer-Begleit-Brigade, SS-Panzer-Abteilung 506

| Camp | Nombre | Unité | Autour de | Case | x, y | Rôle |
|---|---|---|---|---|---|---|
| Allemand | 3 | StuG III | Saint-Vith | K5 | 21910, 16590 | vagues 1 et 2, route de Schönberg |
| Allemand | 3 | Panzer IV | Saint-Vith | K5 | 21040, 17260 | vagues 3 et 4, depuis Nieder-Emmels |
| Allemand | 3 | Tiger II | Saint-Vith | L5 | 22020, 16530 | vague 5 |
| Allemand | 8 | section | Saint-Vith | K5 | 21740, 16420 | toutes les vagues |
| Allié | 3 | section | Saint-Vith | K5 | 21430, 16430 | Prümerberg |
| Allié | 1 | M36 | Saint-Vith | K5 | 21300, 16510 | embuscade |

### M10. Poteau et le pont de Vielsalm

**18-23 déc. 1944** · Poteau, case J5 (18910, 17150) · base : Vielsalm, case I5

- **Objectif :** Garder le carrefour ouvert jusqu'au passage de 12 véhicules, puis faire sauter le pont.
- **Victoire :** 10 véhicules sur 12 à l'ouest de la Salm, pont détruit.
- **Échec :** Moins de 8 véhicules passés.
- **Joueur :** 3 M4A3(76)W, 1 jeep
- **Conditions :** Gel dans la nuit du 22 au 23 : les pistes redeviennent praticables
- **Alliés, historique :** CCA de la 7e DB US, 82e Aéroportée sur la Salm
- **Allemands, historique :** 1. SS-Panzer, Führer-Begleit-Brigade, 9. SS-Panzer

| Camp | Nombre | Unité | Autour de | Case | x, y | Rôle |
|---|---|---|---|---|---|---|
| Allemand | 3 | Jagdpanzer IV | Poteau | J5 | 19450, 17600 | venant de Recht |
| Allemand | 1 | Panther | Poteau | J5 | 19810, 17070 | venant de Rodt |
| Allemand | 3 | section | Poteau | J5 | 19260, 17500 | en lisière |
| Allemand | 2 | Panzer IV | Commanster | J6 | 19190, 15500 | poursuite |
| Allié | 12 | véhicule de convoi | Commanster | J6 | 18790, 15590 | à escorter |
| Allié | 2 | section | Vielsalm | I5 | 17320, 16460 | 82e Aéroportée au pont |

### M11. Parker's Crossroads

**23 déc. 1944** · Baraque de Fraiture, case H6 (14540, 15650) · base : Manhay, case G5

- **Objectif :** Retarder la chute du carrefour de 10 min.
- **Victoire :** 10 min tenues, 6 blindés détruits.
- **Échec :** Carrefour pris avant 6 min.
- **Joueur :** 3 M4A3(75)W, 1 jeep, 1 batterie de 105 mm
- **Conditions :** Clair et très froid, visibilité 1500 m ; aviation des deux camps
- **Alliés, historique :** 3 obusiers du 589th FA Bn, compagnie F du 325th GIR, 87th Cavalry, chars de la TF Kane : 116 hommes environ au carrefour
- **Allemands, historique :** 4. SS-PzGren.-Regiment et 2 compagnies de chars de la 2. SS-Panzer « Das Reich »

| Camp | Nombre | Unité | Autour de | Case | x, y | Rôle |
|---|---|---|---|---|---|---|
| Allemand | 4 | Panzer IV | Baraque de Fraiture | H6 | 14620, 14750 | assaut principal sur la N15 |
| Allemand | 3 | StuG III | Baraque de Fraiture | H6 | 15330, 15510 | flanc est |
| Allemand | 5 | section | Baraque de Fraiture | H6 | 14330, 15090 | infiltration |
| Allemand | 1 | Nebelwerfer | Baraque de Fraiture | H6 | 14590, 14540 | préparation |
| Allié | 3 | obusier de 105 mm | Baraque de Fraiture | H6 | 14530, 15570 | tir direct |
| Allié | 2 | section | Baraque de Fraiture | H6 | 14530, 15710 | garnison |

### M12. Noël à Manhay

**24-27 déc. 1944** · Manhay, case G5 (13620, 16970) · base : Erezée, case F5

- **Objectif :** Phase 1 : rompre le contact de nuit. Phase 2 : reprendre Grandmenil, puis Manhay.
- **Victoire :** Les 2 drapeaux repris, 8 blindés détruits.
- **Échec :** 3 Sherman perdus.
- **Joueur :** 4 M4A3(76)W, 1 jeep, 2 batteries de 105 mm, 1 appel de P-47
- **Conditions :** Phase 1 de nuit ; un char à échappement américain ouvre la colonne allemande
- **Alliés, historique :** CCA de la 7e DB US, TF Brewster, Kane et McGeorge (3e DB US), 289th Infantry, 3/517th PIR
- **Allemands, historique :** 2. SS-Panzer-Division, avant-garde de Panther

| Camp | Nombre | Unité | Autour de | Case | x, y | Rôle |
|---|---|---|---|---|---|---|
| Allemand | 4 | Panther | Manhay | G5 | 13670, 16370 | colonne venant d'Odeigne |
| Allemand | 2 | Panzer IV | Manhay | G5 | 13760, 16180 | seconde vague |
| Allemand | 4 | Panther | Grandmenil | G5 | 12690, 16990 | dans le village et en lisière ouest |
| Allemand | 4 | section | Manhay | G5 | 13620, 17030 | garnison |
| Allemand | 3 | section | Grandmenil | G5 | 12990, 17050 | garnison |
| Allié | 3 | section | Erezée | F5 | 11800, 17100 | barrage du 289th |

### M13. Le pont de Hotton

**21 déc. 1944** · Hotton, case E5 (9670, 16290) · base : Marche-en-Famenne, case E6

- **Objectif :** Tenir le pont avec presque rien.
- **Victoire :** Pont intact, 4 blindés détruits.
- **Échec :** 1 blindé allemand sur la rive ouest.
- **Joueur :** 1 M4A3(75)W et 1 M5A1 au départ, 1 jeep
- **Conditions :** Aube, brume, visibilité 400 m
- **Alliés, historique :** 23rd Armored Engineer Bn, 51st Engineer Combat Bn, éléments du CCR de la 3e DB US
- **Allemands, historique :** 116. Panzer-Division « Windhund »

| Camp | Nombre | Unité | Autour de | Case | x, y | Rôle |
|---|---|---|---|---|---|---|
| Allemand | 3 | Panther | Hotton | F5 | 10380, 16330 | route de Soy |
| Allemand | 2 | Panzer IV | Hotton | F5 | 10320, 16660 | flanc nord |
| Allemand | 4 | section | Hotton | F5 | 10060, 16360 | usine et scierie |
| Allié | 1 | M36 | Hotton | E5 | 9560, 16250 | rive ouest |
| Allié | 2 | section | Hotton | E5 | 9720, 16270 | génie, bazookas |

### M14. Ravitailler la Task Force Hogan

**21-25 déc. 1944** · Marcouray, case F6 (10940, 14920) · base : Soy, case F5

- **Objectif :** Avec les jeeps, trouver une piste sûre ; saboter les chars ; exfiltrer la garnison.
- **Victoire :** 6 groupes sur 8 arrivés à Soy, chars sabotés.
- **Échec :** Moins de 4 groupes sauvés.
- **Joueur :** 2 M4A3(75)W immobilisés (carburant 0), 2 jeeps, 1 M5A1
- **Conditions :** Nuit de Noël, visibilité 300 m ; furtivité, phares coupés
- **Alliés, historique :** TF Hogan (3e DB US), encerclée à sec d'essence, environ 400 hommes
- **Allemands, historique :** 116. Panzer, 560. VGD

| Camp | Nombre | Unité | Autour de | Case | x, y | Rôle |
|---|---|---|---|---|---|---|
| Allemand | 2 | Panzer IV | Marcouray | F6 | 11460, 14620 | encerclement |
| Allemand | 4 | section | Marcouray | F6 | 11370, 15170 | cordon |
| Allemand | 1 | PaK 40 | Beffe | F6 | 10920, 15330 | barrage |
| Allemand | 3 | section | Beffe | F6 | 10800, 15300 | patrouilles |
| Allié | 8 | groupe d'exfiltration | Marcouray | F6 | 10940, 14960 | à escorter |

### M15. La poche de Verdenne

**24-26 déc. 1944** · Verdenne, case E6 (9030, 15350) · base : Marche-en-Famenne, case E6

- **Objectif :** Couper le village, puis réduire les blindés pris dans le bois.
- **Victoire :** 9 blindés détruits, drapeau capturé.
- **Échec :** Route Marche-Hotton coupée pendant 90 s.
- **Joueur :** 3 M4A3(75)W, 1 jeep, 2 batteries de 155 mm
- **Conditions :** Clair, gelé, visibilité 1200 m
- **Alliés, historique :** 333rd et 334th Infantry (84e DI US), 771st Tank Bn
- **Allemands, historique :** 116. Panzer, Kampfgruppe Bayer (Pz.Rgt. 16, PzGren.Rgt. 60)

| Camp | Nombre | Unité | Autour de | Case | x, y | Rôle |
|---|---|---|---|---|---|---|
| Allemand | 4 | Panzer IV | Verdenne | E6 | 9030, 15750 | poche dans le bois |
| Allemand | 2 | Panther | Verdenne | E6 | 9330, 14830 | secours par le sud |
| Allemand | 3 | Panzer IV | Verdenne | E6 | 9540, 14740 | secours par le sud |
| Allemand | 5 | section | Verdenne | E6 | 9060, 15550 | village et château |
| Allemand | 2 | half-track | Verdenne | E6 | 9060, 15650 | Flak |

### M16. Buissonville, Humain, Havrenne

**24-27 déc. 1944** · Humain, case D6 (7000, 14610) · base : Ciney, case C5

- **Objectif :** Détruire la colonne de Buissonville, tenir Havrenne, prendre Humain.
- **Victoire :** Les 3 drapeaux tenus en même temps.
- **Échec :** Buissonville reprise par l'ennemi.
- **Joueur :** 4 M4A3(76)W, 1 jeep, 1 batterie de 105 mm, 1 appel de P-38
- **Conditions :** Ciel clair, visibilité 1500 m
- **Alliés, historique :** CCA et CCR de la 2e DB US, 24th Cavalry Squadron
- **Allemands, historique :** Panzer-Lehr, 9. Panzer-Division

| Camp | Nombre | Unité | Autour de | Case | x, y | Rôle |
|---|---|---|---|---|---|---|
| Allemand | 2 | PaK 40 | Buissonville | D6 | 6230, 14730 | couvre le ponceau |
| Allemand | 6 | camion | Buissonville | D6 | 6280, 14580 | colonne à détruire |
| Allemand | 4 | Panther | Havrenne | D7 | 7190, 13710 | 3 contre-attaques |
| Allemand | 3 | section | Havrenne | D7 | 7140, 13850 | accompagnent les chars |
| Allemand | 4 | Panther | Humain | D6 | 7180, 14790 | garnison mobile |
| Allemand | 2 | Panzer IV | Humain | D6 | 7000, 14860 | garnison |
| Allemand | 4 | section | Humain | D6 | 7000, 14670 | maisons et château |

### M17. L'arrêt devant la Meuse

**25-26 déc. 1944** · Celles, case B6 (3790, 14970) · base : Ciney, case C5

- **Objectif :** Prendre Celles en tenaille, puis nettoyer la poche de Conneux.
- **Victoire :** 10 blindés et 8 camions détruits, Celles capturée.
- **Échec :** 6 véhicules échappés par Houyet ou Rochefort.
- **Joueur :** 4 M4A3(76)W, 2 jeeps, 2 batteries de 105 mm, 2 appels P-38 / Typhoon
- **Conditions :** Grand soleil et gel, visibilité 2000 m
- **Alliés, historique :** CCB de la 2e DB US (TF A et TF B), 82nd Armored Recon Bn, 29th Armoured Brigade britannique
- **Allemands, historique :** 2. Panzer-Division : Kampfgruppe von Cochenhausen et groupe de reconnaissance von Böhm

| Camp | Nombre | Unité | Autour de | Case | x, y | Rôle |
|---|---|---|---|---|---|---|
| Allemand | 3 | Panther | Celles | C6 | 4120, 15200 | en panne sèche, tirent encore |
| Allemand | 2 | half-track | Celles | B6 | 3790, 14770 | garnison |
| Allemand | 3 | section | Celles | B6 | 3790, 15030 | garnison |
| Allemand | 3 | Panther | Conneux | C6 | 4350, 15250 | bois de Mahenne |
| Allemand | 3 | Panzer IV | Conneux | C6 | 4510, 15190 | bois de Mahenne |
| Allemand | 8 | camion | Conneux | C6 | 4200, 14920 | colonne |
| Allemand | 4 | section | Conneux | C6 | 4450, 15280 | bois |
| Allemand | 2 | Panther | Foy-Notre-Dame | B6 | 3620, 15450 | avant-garde |
| Allemand | 3 | half-track | Foy-Notre-Dame | B6 | 3420, 15580 | avant-garde |

### M18. Un Firefly à Dinant

**23-24 déc. 1944** · Dinant, case B6 (2350, 15710) · base : Dinant, case B6

- **Objectif :** Défendre l'accès au pont sur la Meuse, de nuit puis au lever du jour.
- **Victoire :** Jeep déguisée stoppée, 3 blindés détruits.
- **Échec :** Un véhicule allemand sur le pont.
- **Joueur :** 1 Sherman Firefly (17 pounder) et 2 M4A4, 1 jeep
- **Conditions :** Nuit de lune puis brume, visibilité 800 m
- **Alliés, historique :** 3rd Royal Tank Regiment (29th Armoured Brigade)
- **Allemands, historique :** Pointe de reconnaissance de la 2. Panzer

| Camp | Nombre | Unité | Autour de | Case | x, y | Rôle |
|---|---|---|---|---|---|---|
| Allemand | 1 | jeep déguisée | Dinant | B6 | 2910, 15380 | 22 h, tente le pont |
| Allemand | 2 | Panther | Dinant | B6 | 3120, 15500 | au lever du jour |
| Allemand | 1 | half-track | Dinant | B6 | 3210, 15430 | suit |
| Allié | 1 | canon 6 pounder | Dinant | B6 | 2250, 15710 | au pont |
| Allié | 1 | mines | Dinant | B6 | 2630, 15610 | collier de mines sur la route |

### M19. Clervaux doit tenir

**16-18 déc. 1944** · Clervaux, case J8 (19160, 10930) · base : Allerborn, case I8

- **Objectif :** Freiner la descente de Marnach, puis couvrir l'évacuation par Allerborn.
- **Victoire :** 6 blindés détruits, 1 Sherman exfiltré.
- **Échec :** Pont de la gare perdu avant 8 min.
- **Joueur :** 3 M4A3(75)W, 1 M5A1, 1 jeep
- **Conditions :** Matin de brume, visibilité 500 m
- **Alliés, historique :** 110th Infantry (28e DI US), 707th Tank Bn, compagnie B du 2nd Tank Bn (9e DB US)
- **Allemands, historique :** 2. Panzer-Division, Pz.Rgt. 3

| Camp | Nombre | Unité | Autour de | Case | x, y | Rôle |
|---|---|---|---|---|---|---|
| Allemand | 4 | Panzer IV | Clervaux | J8 | 19760, 10880 | descendent de Marnach |
| Allemand | 2 | StuG III | Clervaux | J8 | 19280, 11620 | arrive par le nord |
| Allemand | 5 | section | Clervaux | J8 | 19600, 11010 | crêtes et lacets |
| Allié | 2 | section | Clervaux | J8 | 19190, 10850 | château |
| Allié | 1 | canon 57 mm | Clervaux | J8 | 19310, 10930 | fixe |

### M20. Skyline Drive

**16-18 déc. 1944** · Hosingen, case K9 (20280, 9860) · base : Consthum, case J9

- **Objectif :** Ravitailler les garnisons de Marnach et Hosingen, puis se replier sur Wiltz.
- **Victoire :** 2 livraisons faites, 5 blindés détruits.
- **Échec :** Les 2 garnisons perdues avant livraison.
- **Joueur :** 2 M4A3(75)W, 1 jeep, 1 batterie de 105 mm
- **Conditions :** Projecteurs allemands reflétés par les nuages avant l'aube
- **Alliés, historique :** Compagnies B et K du 110th Infantry, 707th Tank Bn, 103rd Engineers
- **Allemands, historique :** 2. Panzer, 26. VGD, avant-gardes de Panzer-Lehr

| Camp | Nombre | Unité | Autour de | Case | x, y | Rôle |
|---|---|---|---|---|---|---|
| Allemand | 3 | Panzer IV | Hosingen | K9 | 20880, 9860 | montent de l'Our |
| Allemand | 4 | section | Hosingen | K9 | 20670, 9930 | encerclement |
| Allemand | 3 | Panzer IV | Marnach | K8 | 20330, 10920 | venant de Dasburg |
| Allemand | 3 | half-track | Marnach | K8 | 20420, 10780 | suivent |
| Allemand | 5 | section | Marnach | K8 | 20180, 10880 | assaut |
| Allié | 3 | section | Hosingen | K9 | 20280, 9910 | garnison à ravitailler |
| Allié | 2 | section | Marnach | J8 | 19830, 10930 | garnison à ravitailler |

### M21. Les barrages de la N12

**18-19 déc. 1944** · Allerborn, case I8 (17390, 10750) · base : Longvilly, case I8

- **Objectif :** Gagner 8 min sur l'itinéraire de Bastogne.
- **Victoire :** 8 min tenues et 1 Sherman rentré à Bastogne.
- **Échec :** Tous les chars perdus avant 5 min.
- **Joueur :** 3 M4A3(75)W, 1 jeep
- **Conditions :** Nuit tombante, visibilité 300 m ; véhicules en feu = éclairage
- **Alliés, historique :** CCR de la 9e DB US : TF Rose, TF Harper, TF Booth
- **Allemands, historique :** 2. Panzer-Division, viseurs infrarouges évoqués mais discutés

| Camp | Nombre | Unité | Autour de | Case | x, y | Rôle |
|---|---|---|---|---|---|---|
| Allemand | 4 | Panther | Allerborn | J8 | 18100, 11090 | route de Clervaux |
| Allemand | 2 | Panzer IV | Allerborn | J8 | 18040, 11300 | flanc |
| Allemand | 3 | half-track | Allerborn | J8 | 18370, 11180 | suivent |
| Allemand | 2 | Flak 88 | Longvilly | I8 | 16850, 10800 | embuscade sur la route de repli |
| Allié | 2 | section | Allerborn | I8 | 17490, 10770 | barrage |

### M22. Team Desobry à Noville

**19-20 déc. 1944** · Noville, case H8 (15020, 11480) · base : Bastogne, case H9

- **Objectif :** Tenir 24 h simulées, puis percer vers Foy dans le brouillard.
- **Victoire :** 9 blindés détruits et 2 véhicules rentrés à Foy.
- **Échec :** Église détruite et village pris avant la vague 3.
- **Joueur :** 4 M4A3(76)W, 1 jeep, 1 M18, 1 batterie de 105 mm
- **Conditions :** Brouillard qui se lève par à-coups : visibilité 200 à 1200 m
- **Alliés, historique :** Team Desobry (CCB de la 10e DB US, environ 15 chars moyens), 1/506th PIR, 705th TD Bn
- **Allemands, historique :** 2. Panzer-Division, au moins 30 chars engagés le 19 déc.

| Camp | Nombre | Unité | Autour de | Case | x, y | Rôle |
|---|---|---|---|---|---|---|
| Allemand | 5 | Panzer IV | Noville | H7 | 14860, 12370 | crête nord, visible quand le brouillard se lève |
| Allemand | 4 | Panther | Noville | H8 | 15760, 11800 | route de Bourcy |
| Allemand | 4 | section | Noville | H8 | 15190, 11950 | assaut |
| Allemand | 2 | StuG III | Foy | H8 | 14900, 11120 | coupe la route du retour |
| Allié | 2 | M18 | Noville | H8 | 14990, 11390 | couverture |
| Allié | 3 | section | Noville | H8 | 15020, 11540 | parachutistes |

### M23. Magéret et Neffe

**18-20 déc. 1944** · Magéret, case H8 (15750, 10120) · base : Bastogne, case H9

- **Objectif :** Dégager la colonne bloquée de Longvilly ou, à défaut, sauver le PC de Neffe.
- **Victoire :** 4 véhicules sur 8 dégagés, PC évacué.
- **Échec :** PC pris avec sa garnison.
- **Joueur :** 3 M4A3(76)W, 1 jeep
- **Conditions :** Brume et pluie glacée, visibilité 500 m
- **Alliés, historique :** Team Cherry (CCB de la 10e DB US), 501st PIR
- **Allemands, historique :** Panzer-Lehr-Division, 26. VGD

| Camp | Nombre | Unité | Autour de | Case | x, y | Rôle |
|---|---|---|---|---|---|---|
| Allemand | 3 | Panzer IV | Magéret | I8 | 16030, 10020 | dans le village |
| Allemand | 2 | StuG III | Magéret | H8 | 15960, 10680 | côté Bizory |
| Allemand | 3 | section | Magéret | H8 | 15750, 10180 | garnison |
| Allemand | 2 | Panzer IV | Neffe | H9 | 15400, 9710 | attaque du château |
| Allié | 8 | véhicule de convoi | Longvilly | I8 | 16270, 10270 | colonne bloquée |
| Allié | 2 | section | Neffe | H9 | 14980, 9650 | PC de Cherry |

### M24. Marvie et la colline 500

**20-24 déc. 1944** · Marvie, case H9 (14640, 9190) · base : Bastogne, case H9

- **Objectif :** Repousser l'assaut de jour, puis l'assaut de nuit du 23.
- **Victoire :** 4 blindés détruits le jour, 6 la nuit.
- **Échec :** Drapeau perdu et 2 blindés passés vers Bastogne.
- **Joueur :** 3 M4A3(76)W, 1 batterie de 105 mm
- **Conditions :** Jour gris, puis nuit claire éclairée par une grange en feu
- **Alliés, historique :** Team O'Hara, 327th GIR
- **Allemands, historique :** Panzer-Lehr (901. PzGren.Rgt.)

| Camp | Nombre | Unité | Autour de | Case | x, y | Rôle |
|---|---|---|---|---|---|---|
| Allemand | 4 | Panzer IV | Marvie | H9 | 15300, 8730 | assaut du 20 |
| Allemand | 3 | half-track | Marvie | H9 | 15380, 8670 | suivent |
| Allemand | 6 | Panzer IV | Marvie | H9 | 14590, 8610 | assaut de nuit du 23 |
| Allemand | 3 | section | Marvie | H9 | 14730, 8700 | colline 500 |
| Allié | 2 | section | Marvie | H9 | 14640, 8990 | colline 500 |
| Allié | 1 | half-track | Marvie | H9 | 14490, 9190 | appui |

### M25. Noël à Champs et Hemroulle

**25 déc. 1944** · Hemroulle, case G8 (13650, 10230) · base : Bastogne, case H9

- **Objectif :** Détruire la percée de 18 Panzer IV avant Bastogne.
- **Victoire :** 9 Panzer IV détruits (échelle 1/2).
- **Échec :** 2 blindés entrés dans Bastogne.
- **Joueur :** 3 M4A3(76)W, 1 M18, 2 batteries de 105 mm
- **Conditions :** Avant l'aube, neige, silhouettes peintes en blanc
- **Alliés, historique :** 502nd PIR, 327th GIR, 705th TD Bn, éléments de la 10e DB US
- **Allemands, historique :** 15. Panzergrenadier-Division (Kampfgruppe Maucke), 26. VGD

| Camp | Nombre | Unité | Autour de | Case | x, y | Rôle |
|---|---|---|---|---|---|---|
| Allemand | 5 | Panzer IV | Hemroulle | G8 | 12800, 10540 | groupe sud |
| Allemand | 4 | Panzer IV | Champs | G8 | 12690, 10630 | groupe nord |
| Allemand | 3 | section | Hemroulle | G8 | 12880, 10440 | portés sur les chars |
| Allemand | 4 | section | Champs | G8 | 12930, 10930 | assaut du village |
| Allié | 2 | M18 | Champs | G8 | 13280, 10480 | lisière du bois |
| Allié | 2 | section | Champs | G8 | 13280, 10780 | garnison |

### M26. Le corridor de la 4e DB

**22-24 déc. 1944** · Warnach, case H11 (14270, 5970) · base : Arlon, case H12

- **Objectif :** Franchir la Sûre à Martelange, prendre Warnach et Bigonville.
- **Victoire :** Les 3 drapeaux capturés.
- **Échec :** 4 Sherman perdus.
- **Joueur :** 4 M4A3(75)W, 1 jeep, 1 batterie de 105 mm
- **Conditions :** Neige, gel, visibilité 1200 m
- **Alliés, historique :** CCA (Martelange, Warnach) et CCR (Bigonville) de la 4e DB US, 35th et 37th Tank Bn
- **Allemands, historique :** 5. Fallschirmjäger-Division, StuG de la brigade 11

| Camp | Nombre | Unité | Autour de | Case | x, y | Rôle |
|---|---|---|---|---|---|---|
| Allemand | 2 | PaK 40 | Martelange | H11 | 14470, 5420 | rive nord |
| Allemand | 3 | section | Martelange | H11 | 14410, 5390 | rive nord, pont détruit |
| Allemand | 3 | StuG III | Warnach | H10 | 14270, 6120 | entre les maisons |
| Allemand | 5 | section | Warnach | H10 | 14270, 6030 | maison par maison |
| Allemand | 1 | Panther | Bigonville | H11 | 15480, 5990 | enterré |
| Allemand | 1 | StuG III | Bigonville | H11 | 15660, 5950 | mobile |
| Allemand | 5 | section | Bigonville | H11 | 15540, 5790 | garnison |

### M27. Le piège de Chaumont

**23-25 déc. 1944** · Chaumont, case G10 (13270, 7130) · base : Neufchâteau, case F10

- **Objectif :** Prendre le village, puis survivre à la contre-attaque venue des hauteurs.
- **Victoire :** 5 StuG détruits, village tenu.
- **Échec :** Village perdu après l'avoir pris.
- **Joueur :** 4 M4A3(75)W, 1 jeep, 1 appel de P-47
- **Conditions :** Dégel de surface : les champs autour du village sont en boue (vitesse x0,4)
- **Alliés, historique :** CCB de la 4e DB US, 8th Tank Bn, 10th AIB
- **Allemands, historique :** 5. Fallschirmjäger-Division, 11e brigade de canons d'assaut, 26. VGD

| Camp | Nombre | Unité | Autour de | Case | x, y | Rôle |
|---|---|---|---|---|---|---|
| Allemand | 5 | StuG III | Chaumont | G10 | 13510, 7790 | contre-attaque, 3 min après la capture |
| Allemand | 4 | section | Chaumont | G10 | 13270, 7190 | garnison |
| Allemand | 3 | section | Chaumont | G10 | 13570, 7650 | portés sur les StuG |

### M28. Cobra King : la percée d'Assenois

**26 déc. 1944** · Assenois, case G9 (13630, 8680) · base : Neufchâteau, case F10

- **Objectif :** Départ de Clochimont. Foncer jusqu'à Bastogne sans s'arrêter.
- **Victoire :** Le Jumbo atteint le drapeau de Bastogne avant la nuit (5 min).
- **Échec :** Jumbo détruit ou temps écoulé.
- **Joueur :** 1 M4A3E2 Jumbo et 3 M4A3(75)W, 4 batteries (tir préparatoire unique)
- **Conditions :** Fin d'après-midi, soleil rasant ; tombée de la nuit à 5 min
- **Alliés, historique :** 37th Tank Bn (Abrams) et 53rd AIB, compagnie C (Boggess) en tête
- **Allemands, historique :** 26. VGD, 5. Fallschirmjäger-Division

| Camp | Nombre | Unité | Autour de | Case | x, y | Rôle |
|---|---|---|---|---|---|---|
| Allemand | 2 | PaK 40 | Clochimont | G9 | 13240, 8310 | bord de route |
| Allemand | 2 | PaK 40 | Assenois | G9 | 13730, 8850 | sortie nord |
| Allemand | 1 | Flak 88 | Assenois | G9 | 13500, 8900 | flanc ouest |
| Allemand | 4 | section | Assenois | G9 | 13630, 8740 | caves |
| Allemand | 1 | mines | Assenois | G9 | 13720, 9020 | mines Teller posées sur la route |
| Allié | 2 | section | Bastogne | H9 | 14020, 9310 | 326th Engineers, bunker de liaison |

### M29. La Sûre gelée

**22-26 déc. 1944** · Heiderscheid, case J10 (18560, 6660) · base : Ettelbruck, case K11

- **Objectif :** Prendre Heiderscheid, repousser la contre-attaque, puis enlever Eschdorf.
- **Victoire :** 7 blindés détruits, Heiderscheid et Eschdorf capturés.
- **Échec :** Heiderscheid reprise par l'ennemi.
- **Joueur :** 3 M4A3(75)W, 1 jeep, 2 batteries de 105 mm
- **Conditions :** Froid vif, visibilité 1200 m
- **Alliés, historique :** 80e et 26e DI US, 702nd et 735th Tank Bn, TF Hamilton
- **Allemands, historique :** Führer-Grenadier-Brigade, 79. et 352. VGD

| Camp | Nombre | Unité | Autour de | Case | x, y | Rôle |
|---|---|---|---|---|---|---|
| Allemand | 4 | Panzer IV | Heiderscheid | I10 | 17980, 7060 | contre-attaque |
| Allemand | 3 | StuG III | Heiderscheid | J10 | 18180, 7310 | contre-attaque |
| Allemand | 4 | section | Heiderscheid | J10 | 18140, 7080 | avec les blindés |
| Allemand | 2 | Panther | Eschdorf | I10 | 17640, 6830 | garnison |
| Allemand | 2 | StuG III | Eschdorf | I10 | 17830, 6840 | garnison |
| Allemand | 4 | section | Eschdorf | I10 | 17680, 6640 | garnison |

### M30. La Petite Suisse

**16-20 déc. 1944** · Berdorf, case M11 (24140, 5480) · base : Consdorf, case L11

- **Objectif :** Relever le Parc Hôtel de Berdorf, puis la manufacture d'Echternach.
- **Victoire :** 2 garnisons évacuées (8 groupes sur 12).
- **Échec :** 2 Sherman perdus dans la gorge.
- **Joueur :** 3 M4A3(75)W, 1 M5A1, 1 jeep, 1 batterie de 105 mm
- **Conditions :** Gorges et bois : visibilité 300 m, Panzerfaust nombreux
- **Alliés, historique :** 12th Infantry (4e DI US), CCA de la 10e DB US (TF Standish, Riley, Chamberlain), 70th Tank Bn
- **Allemands, historique :** 212. et 276. VGD

| Camp | Nombre | Unité | Autour de | Case | x, y | Rôle |
|---|---|---|---|---|---|---|
| Allemand | 1 | StuG III | Berdorf | M11 | 24390, 5730 | centre du village |
| Allemand | 5 | section | Berdorf | M11 | 24240, 5650 | maisons |
| Allemand | 1 | Nebelwerfer | Berdorf | M11 | 24900, 5990 | rive est |
| Allemand | 1 | PaK 40 | Müllerthal | L11 | 23540, 4650 | sortie de gorge |
| Allemand | 4 | section | Müllerthal | L11 | 23600, 4580 | rochers |
| Allemand | 2 | StuG III | Echternach | M11 | 25430, 5360 | près du pont |
| Allemand | 5 | section | Echternach | M11 | 25310, 5370 | vieille ville |
| Allié | 1 | section | Berdorf | M11 | 24140, 5520 | Parc Hôtel |
| Allié | 1 | section | Echternach | M11 | 25260, 5150 | manufacture de chapeaux |

### M31. L'embuscade de Lutrebois

**30 déc. 1944** · Lutrebois, case H9 (14610, 8390) · base : Assenois, case G9

- **Objectif :** Couper la colonne blindée avant la route Arlon-Bastogne.
- **Victoire :** 8 blindés détruits.
- **Échec :** 2 blindés sur la N4 pendant 60 s.
- **Joueur :** 3 M4A3(76)W, 1 jeep, 1 appel de P-47
- **Conditions :** Brume le matin, clair l'après-midi
- **Alliés, historique :** 35e DI US, 35th Tank Bn et 51st AIB (4e DB US)
- **Allemands, historique :** 1. SS-Panzer (LSSAH), 167. VGD

| Camp | Nombre | Unité | Autour de | Case | x, y | Rôle |
|---|---|---|---|---|---|---|
| Allemand | 6 | Panzer IV | Lutrebois | H9 | 15360, 8120 | colonne longeant le bois |
| Allemand | 2 | Panther | Lutrebois | H9 | 15500, 8550 | appui |
| Allemand | 4 | section | Lutrebois | H9 | 15100, 8300 | dans les bois |
| Allié | 2 | section | Lutrebois | H9 | 14460, 8390 | 137th / 134th Infantry |

### M32. Les Tiger de Wardin

**2-4 janv. 1945** · Wardin, case H9 (15650, 9250) · base : Bastogne, case H9

- **Objectif :** Prendre Wardin sans affronter les Tiger de face.
- **Victoire :** Drapeau capturé, 2 Tiger II détruits.
- **Échec :** 3 Sherman perdus.
- **Joueur :** 4 M4A3(76)W, 1 jeep, 2 batteries de 155 mm
- **Conditions :** Neige épaisse, ciel bas, visibilité 700 m
- **Alliés, historique :** 6e DB US (15th, 68th et 69th Tank Bn)
- **Allemands, historique :** s.Pz.Abt. 506 (Tiger II), 12. SS-Panzer, 26. VGD

| Camp | Nombre | Unité | Autour de | Case | x, y | Rôle |
|---|---|---|---|---|---|---|
| Allemand | 3 | Tiger II | Wardin | I9 | 16310, 9490 | en surveillance, immobiles |
| Allemand | 2 | Panzer IV | Wardin | H9 | 15790, 9630 | mobiles |
| Allemand | 3 | section | Wardin | H9 | 15650, 9310 | village |
| Allemand | 3 | Panzer IV | Magéret | I8 | 16150, 10120 | flanc nord |

### M33. Baptême du feu à Chenogne

**30 déc. 1944 - 2 janv. 1945** · Chenogne, case G9 (12150, 9220) · base : Neufchâteau, case F10

- **Objectif :** Prendre Chenogne puis atteindre Mande-Saint-Étienne.
- **Victoire :** 2 drapeaux capturés, 5 blindés détruits.
- **Échec :** 4 Sherman perdus.
- **Joueur :** 4 M4A3(75)W, 1 jeep, 1 batterie de 105 mm
- **Conditions :** Neige et brouillard givrant, visibilité 600 m
- **Alliés, historique :** 11e DB US, 41st Tank Bn, 21st et 63rd AIB
- **Allemands, historique :** Führer-Begleit-Brigade, 3. Panzergrenadier-Division

| Camp | Nombre | Unité | Autour de | Case | x, y | Rôle |
|---|---|---|---|---|---|---|
| Allemand | 3 | Panther | Chenogne | G9 | 12350, 9570 | lisière nord |
| Allemand | 2 | StuG III | Chenogne | G9 | 12490, 9280 | flanc |
| Allemand | 3 | section | Chenogne | G9 | 12150, 9280 | village |
| Allemand | 2 | StuG III | Mande-Saint-Étienne | G9 | 12770, 9890 | second objectif |
| Allemand | 3 | section | Mande-Saint-Étienne | G8 | 12870, 10230 | second objectif |

### M34. Bure, avec les Britanniques

**3-5 janv. 1945** · Bure, case D8 (6950, 11700) · base : Rochefort, case D7

- **Objectif :** Prendre le village et le garder contre 5 contre-attaques.
- **Victoire :** Drapeau tenu 10 min, 5 blindés détruits.
- **Échec :** 4 Sherman perdus.
- **Joueur :** 1 Sherman Firefly et 3 M4A4, 1 batterie de 25 pounder
- **Conditions :** Blizzard, visibilité 300 à 600 m
- **Alliés, historique :** 13th (Lancashire) Parachute Bn, 2nd Fife and Forfar Yeomanry, 23rd Hussars
- **Allemands, historique :** Panzer-Lehr puis 2. Panzer ; « Tiger » signalés par les Alliés, sans doute d'autres blindés

| Camp | Nombre | Unité | Autour de | Case | x, y | Rôle |
|---|---|---|---|---|---|---|
| Allemand | 3 | Panther | Bure | D8 | 7150, 11350 | contre-attaques |
| Allemand | 2 | Jagdpanzer IV | Bure | D8 | 7290, 11640 | embuscade |
| Allemand | 4 | section | Bure | D8 | 6950, 11760 | maisons |
| Allemand | 1 | PaK 40 | Bure | D8 | 6850, 11420 | crête |
| Allié | 3 | section | Bure | D8 | 6730, 11970 | 13 Para |

### M35. Remontée vers La Roche

**3-11 janv. 1945** · Samrée, case G6 (12850, 14640) · base : Erezée, case F5

- **Objectif :** Prendre Dochamps, Samrée, puis le pont de La Roche.
- **Victoire :** Les 3 drapeaux capturés, pont de La Roche intact.
- **Échec :** 4 Sherman perdus.
- **Joueur :** 4 M4A3(76)W, 1 jeep, 2 batteries de 155 mm
- **Conditions :** Neige 30 cm, verglas : glissade sur route, visibilité 400 m
- **Alliés, historique :** 2e et 3e DB US (VII Corps), 84e DI US ; 51st Highland Division à l'ouest de l'Ourthe
- **Allemands, historique :** 2. SS-Panzer, 116. Panzer, 560. VGD

| Camp | Nombre | Unité | Autour de | Case | x, y | Rôle |
|---|---|---|---|---|---|---|
| Allemand | 2 | PaK 40 | Dochamps | G6 | 12650, 15680 | sommet des lacets |
| Allemand | 1 | StuG III | Dochamps | G6 | 12820, 15500 | mobile |
| Allemand | 4 | section | Dochamps | G6 | 12600, 15440 | village |
| Allemand | 3 | Panzer IV | Samrée | G6 | 12800, 14940 | crête |
| Allemand | 2 | PaK 40 | Samrée | G6 | 12970, 14970 | crête |
| Allemand | 2 | Panther | La Roche-en-Ardenne | F6 | 11990, 14280 | rive nord |
| Allemand | 3 | PaK 40 | La Roche-en-Ardenne | F7 | 11770, 13760 | rive sud |
| Allemand | 5 | section | La Roche-en-Ardenne | F6 | 11770, 14070 | ruines |

### M36. Jonction à Houffalize

**13-16 janv. 1945** · Houffalize, case H7 (15390, 12950) · base : Noville, case H8

- **Objectif :** Atteindre l'Ourthe et le contact radio avec l'autre armée.
- **Victoire :** 1 Sherman et 1 jeep au bord de l'Ourthe, liaison radio faite.
- **Échec :** 2 jeeps perdues.
- **Joueur :** 4 M4A3(76)W, 2 jeeps
- **Conditions :** Matin blanc, visibilité 800 m
- **Alliés, historique :** 11e DB US (41st Cavalry) par le sud, 2e DB US par le nord
- **Allemands, historique :** Arrière-gardes de la 116. Panzer, 2. et 9. SS-Panzer

| Camp | Nombre | Unité | Autour de | Case | x, y | Rôle |
|---|---|---|---|---|---|---|
| Allemand | 2 | Flak 88 | Houffalize | H7 | 15450, 13290 | rive nord |
| Allemand | 2 | Panther | Houffalize | H7 | 15270, 12520 | route de Noville |
| Allemand | 4 | section | Houffalize | H7 | 15390, 13030 | ruines |
| Allemand | 2 | StuG III | Noville | H8 | 15190, 11950 | premier verrou |
| Allemand | 1 | mines | Houffalize | H7 | 15140, 12520 | route minée |

### M37. Retour à Saint-Vith

**20-23 janv. 1945** · Saint-Vith, case K5 (21040, 16360) · base : Malmedy, case J3

- **Objectif :** Passer le défilé d'Ondenval, prendre Born puis Saint-Vith.
- **Victoire :** Drapeau de Saint-Vith capturé.
- **Échec :** 4 Sherman perdus.
- **Joueur :** 4 M4A3(76)W peints en blanc, 1 jeep, 2 batteries de 155 mm, 1 appel de P-47
- **Conditions :** Neige profonde (hors route x0,35), visibilité 900 m
- **Alliés, historique :** 7e DB US (CCA, CCB), XVIII Airborne Corps, 1re DI US à Ondenval
- **Allemands, historique :** 18. VGD, 3. Fallschirmjäger-Division

| Camp | Nombre | Unité | Autour de | Case | x, y | Rôle |
|---|---|---|---|---|---|---|
| Allemand | 2 | StuG III | Ondenval | K4 | 21070, 18580 | sortie du défilé |
| Allemand | 2 | PaK 40 | Ondenval | K4 | 20960, 18610 | sortie du défilé |
| Allemand | 3 | StuG III | Saint-Vith | K5 | 21040, 16860 | hauteurs nord |
| Allemand | 1 | Tiger II | Saint-Vith | K5 | 21300, 16510 | panne de moteur, statique |
| Allemand | 5 | section | Saint-Vith | K5 | 21040, 16440 | ruines |

### M38. L'embouteillage de Dasburg

**22-28 janv. 1945** · Dasburg, case K8 (21060, 10820) · base : Clervaux, case J8

- **Objectif :** Atteindre la rive ouest de l'Our et bloquer la retraite.
- **Victoire :** 20 véhicules détruits. Fin de campagne.
- **Échec :** 10 véhicules passés à l'est.
- **Joueur :** 4 M4A3(76)W, 2 jeeps, 3 appels de P-47
- **Conditions :** Ciel limpide, neige, visibilité 2000 m
- **Alliés, historique :** XII et III Corps, 6e DB US, XIX Tactical Air Command
- **Allemands, historique :** Colonnes en retraite de la 5. Panzerarmee et de la 7. Armee

| Camp | Nombre | Unité | Autour de | Case | x, y | Rôle |
|---|---|---|---|---|---|---|
| Allemand | 12 | camion | Dasburg | K8 | 20570, 10910 | colonne à l'arrêt, 40 m d'intervalle |
| Allemand | 6 | half-track | Dasburg | K8 | 20260, 10890 | colonne |
| Allemand | 3 | Panther | Dasburg | K8 | 20400, 11060 | arrière-garde |
| Allemand | 3 | Flak 88 | Dasburg | K8 | 21310, 10860 | rive est |
| Allemand | 2 | casemate | Dasburg | K8 | 21260, 10790 | Westwall |
| Allié | 2 | section | Marnach | K8 | 20030, 10880 | tête d'infanterie |

## 11. Règles de victoire et score

- **Campagne libre.** Le joueur choisit parmi les missions ouvertes à la date courante. Une mission perdue ne bloque pas la campagne, mais le lieu reste `D` une phase de plus.
- **Défaite de campagne :** un blindé allemand franchit la Meuse, ou trois camps alliés sont capturés.
- **Victoire de campagne :** au 28 janvier, tous les lieux dont le code finit par `A` sont alliés et au moins 25 missions sont réussies.
| Action | Points |
|---|---|
| Panzer IV, StuG III | 100 |
| Jagdpanzer IV, Panther | 200 |
| Jagdpanther, Tiger II | 400 |
| Canon antichar, casemate | 80 |
| Camion, half-track | 30 |
| Drapeau de village / ville | 300 / 600 |
| Pont sauvé ou détruit selon l’objectif | 400 |
| Groupe ou véhicule exfiltré | 150 |
| Sherman perdu | -250 |
| Tir sur un allié | -500 |

## 12. Format des données

`carte_ardennes.json`, en UTF-8, toutes les longueurs en mètres de jeu :

```json
{
  "monde":      { "largeur": 28000, "hauteur": 26000, "case": 2000, "origine": "sud-ouest" },
  "lieux":      [ { "id": "bastogne", "numero": "11-01", "nom": "Bastogne", "type": "V", "secteur": 11,
                    "x": 14140, "y": 9640, "case": "H9", "lat": 50.003, "lon": 5.718,
                    "controle": "AACCCA", "cibles": "...", "ennemi": "..." } ],
  "routes":     [ { "nom": "N15", "classe": 1, "de": "foy", "vers": "noville", "points": [[x, y], ...] } ],
  "rivieres":   [ { "nom": "Our", "largeur": 80, "points": [...] } ],
  "ponts":      [ { "nom": "Pont de Dasburg", "riviere": "Our", "x": 0, "y": 0, "de": "...", "vers": "..." } ],
  "forets":     [ { "nom": "Bois Jacques", "polygone": [...] } ],
  "frontieres": [ ... ], "fronts": [ ... ], "poche_bastogne": [ ... ], "axes": [ ... ],
  "missions":   [ { "numero": 28, "titre": "...", "lieu": "assenois", "base": "neufchateau", "groupes": [ ... ] } ]
}
```

Conversion vers un moteur à axe vertical `Y` (Three.js, Godot) : `position = (x, 0, -y)`.

## 13. Liste de contrôle

- [ ] Les 173 lieux sont présents, avec drapeau, bâtiment repère et nom sur la carte en jeu
- [ ] Le pilote automatique relie deux lieux quelconques par la route
- [ ] Les 6 véhicules se pilotent et reçoivent des ordres depuis la carte
- [ ] Le contrôle des lieux change selon la phase
- [ ] Les ponts se détruisent et le graphe routier se met à jour
- [ ] La forêt bloque la vue et les blindés
- [ ] Le Sherman de 75 mm ne perce pas un Panther de face
- [ ] La visibilité suit les conditions de chaque mission
- [ ] Les 38 missions se gagnent et se perdent selon leurs critères
- [ ] 60 images par seconde avec 12 blindés, 24 sections et 9 cases chargées
- [ ] Les lieux de mémoire n'ont ni ennemi ni score

## 14. Limites et sources

- **Coordonnées.** 102 lieux viennent de la base GeoNames ; 71 (marqués `~`) sont placés de mémoire, à 1 ou 2 km réels près. À cette compression, l'écart en jeu reste sous 500 m.
- **Tracés.** Routes, rivières, forêts et lignes de front sont simplifiés pour le jeu. Ce n'est pas une carte d'état-major. Les numéros de route N1x et N2x sont en partie des noms de jeu.
- **Contrôle par phase.** Le code résume une situation souvent confuse. Les dates de janvier, surtout, sont arrondies à la phase. Il vient en partie de connaissances générales et mérite une relecture avant tout usage pédagogique.
- **Pertes.** Les revendications de chars détruits, des deux côtés, sont souvent exagérées. Les « Tiger » signalés à Bure et ailleurs étaient souvent d'autres blindés.
- **Ponts.** L'état historique des ponts secondaires (Grand-Halleux, Vianden, Wiltz, Diekirch, La Roche, Esch-sur-Sûre) est reconstitué et reste à vérifier.
- **Exhaustivité.** La carte couvre tous les grands secteurs. Les hameaux et accrochages de section ne sont pas tous repris.

- [Hugh M. Cole, The Ardennes: Battle of the Bulge (histoire officielle US), chapitres VI, VIII, X, XVI à XIX et XXI à XXIII](https://ibiblio.org/hyperwar/USA/USA-E-Ardennes/index.html) · [U.S. Army edition (PDF), page 146 — Defense of Höfen](https://history.army.mil/portals/143/Images/Publications/catalog/7-8.pdf#page=146)
- [Wikipédia, Battle of the Bulge (effectifs, pertes, chronologie)](https://en.wikipedia.org/wiki/Battle_of_the_Bulge)
- [Wikipédia, Battle of the Bulge order of battle](https://en.wikipedia.org/wiki/Battle_of_the_Bulge_order_of_battle)
- [Wikipédia et ParaData, Battle of Bure](https://paradata.org.uk/node/11092)
- [The Tank Museum, German Panzer Forces](https://tankmuseum.org/?p=50928)
- [MobyGames, Sherman M4](https://www.mobygames.com/game/14566/sherman-m4/)
- [Transcription de la notice de Sherman M4 (Amiga)](https://otakon273.duckdns.org/Consoles/ROM-ISO/Commodore/Amiga/GameBase%20Amiga%201.6/Extras/Instructions/S/Sherman%20M4.txt)

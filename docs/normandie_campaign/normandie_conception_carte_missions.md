# SHERMAN M4 – Campagne de Normandie 1944
## Document de conception de la carte et des missions

> Carte unique et continue couvrant tout le théâtre de la bataille de Normandie (6 juin – 30 août 1944), de Cherbourg à la Seine et d'Avranches à Alençon, avec des distances compressées pour un jeu de char en 3D simple. Le document fixe la géographie, la position de chaque lieu, la campagne de 45 missions (objectifs, effectifs historiques, effectifs en jeu, positions, déclencheurs) et les règles d'intégration.

**Fichiers associés**

| Fichier | Contenu |
|---|---|
| `carte_normandie_complete.png` | Carte complète : côte, fleuves, routes, terrains, tous les lieux nommés, grille de secteurs, départs de missions |
| `carte_fronts_missions.png` | Même carte avec les lignes de front successives et l'emprise de chaque mission |
| `normandie_carte_donnees.json` | Toutes les données de ce document au format machine (import direct dans le moteur) |

---

## Sommaire

1. Principes de jeu repris
2. Repère et compression des distances
3. Géographie de la carte
4. Index des lieux
5. Gabarits des localités et des objets
6. Catalogue des unités
7. Ordre de bataille
8. Chronologie et lignes de front
9. Campagne : les 45 missions
10. Logistique, dépôts et points de réparation
11. Intégration technique
12. Sources, limites et précautions

---

## 1. Principes de jeu repris

La carte respecte l'esprit des simulations de char de la fin des années 80 :

- **Sol plat, sans relief.** Les hauteurs historiques (cote 112, Mont Pinçon, cote 262…) sont des *plateaux décoratifs* de 2 à 6 m, sans pente de calcul, qui donnent seulement un **bonus d'observation** (portée de détection +50 %) à l'unité qui s'y trouve.
- **3D simple** : bâtiments en volumes plats (cubes, toits à 2 pans), haies en murs verts bas, arbres en cônes ou cylindres, routes en bandes.
- **Vue cockpit + carte tactique** : la carte de ce document est la carte affichée en jeu (touche *Carte*), avec la grille de secteurs A1 à N10.
- **Un char joueur** commandant un peloton de 2 à 6 chars IA, avec l'infanterie et les appuis (artillerie, aviation, marine) appelés par menu.
- **Munitions** : perforant (AP) contre les blindés, explosif (HE) contre l'infanterie, les canons et les bunkers ; fumigène pour masquer ou marquer une cible.
- **Carburant, munitions, réparations** gérés par des dépôts fixes (section 10).

## 2. Repère et compression des distances

### 2.1 Repère

- Carte de **42 km × 30 km** (unités en mètres de jeu). Origine **(0 ; 0) au coin sud-ouest**, **X vers l'est**, **Y vers le nord**.
- **Secteurs de 3 km** : colonnes **A à N** (ouest → est), rangées **1 à 10** (sud → nord). Exemple : Caen est en I7.
- Toutes les coordonnées du document sont arrondies à 10 m.

### 2.2 Méthode de compression

Les positions réelles (latitude, longitude) sont projetées puis **compressées de façon non linéaire, axe par axe** : les zones riches en combats (plages, Caen, Saint-Lô, Falaise) sont moins comprimées que les zones de transit (Pays de Caux, Eure, sud de l'Orne). L'ordre et l'orientation des lieux sont conservés : un joueur qui connaît la Normandie s'y retrouve. Une passe de séparation garantit ensuite **au moins 520 m entre deux lieux**, pour que chaque village ait la place d'exister.

| Axe | Bande réelle | Distance réelle (km) | Distance en jeu (km) | Facteur (réel / jeu) |
|---|---|---|---|---|
| Longitude | 1.98°O → 1.65°O | 24 | 2.5 | ×9.6 |
| Longitude | 1.65°O → 1.15°O | 36 | 8.5 | ×4.3 |
| Longitude | 1.15°O → 0.85°O | 22 | 5.0 | ×4.4 |
| Longitude | 0.85°O → 0.20°O | 47 | 14.0 | ×3.4 |
| Longitude | 0.20°O → 0.25°E | 33 | 6.0 | ×5.5 |
| Longitude | 0.25°E → 1.80°E | 113 | 6.0 | ×18.8 |
| Latitude | 48.40°N → 48.70°N | 33 | 5.0 | ×6.7 |
| Latitude | 48.70°N → 49.00°N | 33 | 6.5 | ×5.1 |
| Latitude | 49.00°N → 49.42°N | 47 | 14.0 | ×3.3 |
| Latitude | 49.42°N → 49.76°N | 38 | 4.5 | ×8.4 |

**Règle d'or pour les graphistes** : la compression s'applique aux *distances entre lieux*, pas aux objets. Un bâtiment, un char ou une haie restent à l'échelle 1:1. Les localités gardent donc une emprise réaliste (section 5) et ce sont les campagnes entre elles qui sont raccourcies.

### 2.3 Distances de référence

| Trajet | Réel (km, vol d'oiseau) | En jeu (km) | Facteur | Durée en jeu à 25 km/h |
|---|---|---|---|---|
| Pegasus Bridge (Bénouville) → Ouistreham / Riva Bella | 4.7 | 1.4 | ×3.4 | 3 min |
| Utah Beach (WN5 La Madeleine) → Colleville (Draw E-3, WN62) | 24.3 | 6.0 | ×4.1 | 14 min |
| Carentan → Bayeux | 39.6 | 9.9 | ×4.0 | 24 min |
| Bayeux → Caen | 26.7 | 7.9 | ×3.4 | 19 min |
| Caen → Cote 112 | 10.5 | 3.1 | ×3.4 | 8 min |
| Caen → Falaise | 34.6 | 9.2 | ×3.8 | 22 min |
| Falaise → Chambois | 23.9 | 4.5 | ×5.3 | 11 min |
| Cherbourg → Carentan | 45.9 | 9.3 | ×4.9 | 22 min |
| Saint-Lô → Coutances | 27.0 | 6.4 | ×4.2 | 15 min |
| Coutances → Avranches | 40.9 | 8.5 | ×4.8 | 20 min |
| Avranches → Mortain | 30.8 | 7.0 | ×4.4 | 17 min |
| Alençon → Argentan | 35.7 | 5.6 | ×6.3 | 13 min |
| Caen → Lisieux | 43.0 | 9.3 | ×4.6 | 22 min |
| Lisieux → Rouen | 71.4 | 10.1 | ×7.1 | 24 min |
| Cherbourg → Alençon | 183.1 | 41.6 | ×4.4 | 100 min |
| Cherbourg → Rouen | 197.1 | 36.4 | ×5.4 | 87 min |

## 3. Géographie de la carte

### 3.1 Limites

- **Nord** : la Manche (côte du Cotentin, côte du Bessin et de Nacre, Côte fleurie, estuaire de la Seine, Pays de Caux).
- **Ouest** : la côte ouest du Cotentin jusqu'à la baie du Mont-Saint-Michel.
- **Sud** : la ligne Mont-Saint-Michel – Saint-Hilaire – Domfront – Alençon (sortie vers la Bretagne et Le Mans hors carte).
- **Est** : la Seine de Rouen à Mantes (sortie vers Paris hors carte).
- Mer : zone non navigable sauf pour les Sherman DD (missions de débarquement) et décor naval (navires de ligne, LCT, Mulberry).

### 3.2 Cours d'eau

Les cours d'eau sont **infranchissables hors des ponts et des gués** listés dans l'index (type « Pont / franchissement ») ou créés par une mission. Largeurs en jeu : Seine 120 m ; Orne, Vire, Dives 25 m ; autres 8 à 15 m. Dans les marais bordant la Douve, le Merderet, la Taute et la Dives, la vitesse maximale hors route est réduite de moitié.

| Cours d'eau | Rôle militaire | Franchissements clés |
|---|---|---|
| Seine | Dernière ligne de retraite allemande | Rouen, Elbeuf, Vernon, Mantes (ponts détruits : bacs et ponts de génie) |
| Orne | Coupe Caen en deux, flanc de la tête de pont | Pegasus/Horsa, Caen, Grimbosq, Thury-Harcourt, Écouché, Argentan |
| Canal de Caen | Parallèle à l'Orne | Pegasus Bridge |
| Odon | Axe d'Epsom et de Jupiter | Tourmauville, Gavrus, Baron |
| Dives | Marais à l'est de l'Orne, fond de la poche de Falaise | Troarn, Jort, Morteaux, Trun, Saint-Lambert, gué de Moissy, Chambois |
| Laison | Ligne de défense de Tractable | Rouvres (passage de la Laison) |
| Touques | Ligne de poursuite d'août | Lisieux, Pont-l'Évêque |
| Vire | Sépare les secteurs d'Omaha et d'Utah, traverse Saint-Lô | Isigny, Pont-Hébert, Saint-Lô, Tessy, Vire |
| Taute | Marais Vire-Taute | Saint-Jean-de-Daye (canal) |
| Douve | Marais du Cotentin | Carentan, Saint-Côme, Saint-Sauveur-le-Vicomte |
| Merderet | Inondé par les Allemands | La Fière, Chef-du-Pont |
| Aure | Derrière Omaha | Trévières, Isigny |
| Seulles | Secteur Gold/Juno, Tilly | Courseulles, Tilly |
| Sée | Accès à Avranches | Avranches, Brécey |
| Sélune | Porte de la Bretagne | Pontaubault, Saint-Hilaire |
| Sienne | Ligne de retraite fin juillet | Gavray |
| Risle | Pays d'Auge oriental | Pont-Audemer |
| Eure | Affluent de la Seine | Louviers |
| Iton | Affluent de l'Eure | Évreux |
| Noireau | Bocage sud | Condé-sur-Noireau |
| Souleuvre | Opération Bluecoat | Pont de la Souleuvre (Dickie's Bridge) |
| Laize | Totalize | Bretteville-sur-Laize |

### 3.3 Routes

Les routes sont des bandes de 7 m (nationales) ou 5 m (départementales), vitesse maximale du Sherman (≈ 38 km/h) ; hors route 25 km/h en plaine, 12 km/h en bocage. Les routes tracées sur la carte relient les lieux dans l'ordre suivant :

| Route | Tracé |
|---|---|
| RN13 | Cherbourg → Valognes → Montebourg → Sainte-Mère-Église → Saint-Côme-du-Mont → Carentan → Isigny-sur-Mer → Formigny → Bayeux → Bretteville-l'Orgueilleuse → Caen → Frénouville → Lisieux → Bernay → Évreux → Mantes-la-Jolie |
| Caen-Falaise-Alençon | Caen → Hubert-Folie / Bras → Cintheaux → Potigny → Falaise → Argentan → Sées → Alençon |
| Saint-Lô-Périers-Lessay | Saint-Lô → Hébécrevon → La Chapelle-en-Juger → Périers → Lessay |
| Lessay-La Haye-Valognes | Lessay → La Haye-du-Puits → Saint-Sauveur-le-Vicomte → Valognes |
| Carentan-Périers-Coutances | Carentan → Sainteny → Périers → Coutances |
| Saint-Lô-Coutances | Saint-Lô → Saint-Gilles → Marigny → Coutances |
| Côte ouest | Cherbourg → Flamanville → Barneville-Carteret → Portbail → La Haye-du-Puits |
| Coutances-Granville-Avranches | Coutances → Gavray → Granville → Avranches → Pont de Pontaubault |
| Saint-Lô-Isigny | Saint-Lô → Pont-Hébert → Saint-Jean-de-Daye → Isigny-sur-Mer |
| Bayeux-Saint-Lô | Bayeux → Forêt de Cerisy → Cote 192 → Saint-Lô |
| Saint-Lô-Vire | Saint-Lô → Torigni-sur-Vire → Vire |
| Vire-Mortain-St Hilaire | Vire → Mortain → Saint-Hilaire-du-Harcouët → Pont de Pontaubault |
| Avranches-Villedieu-Vire | Avranches → Brécey → Villedieu-les-Poêles → Percy → Tessy-sur-Vire → Torigni-sur-Vire |
| Caen-Villers-Bocage-Vire | Caen → Aérodrome de Carpiquet → Cheux → Villers-Bocage → Aunay-sur-Odon → Le Bény-Bocage → Vire |
| Bayeux-Tilly-Villers-Bocage | Bayeux → Lingèvres → Tilly-sur-Seulles → Villers-Bocage |
| Caumont-St Martin | Bayeux → Caumont-l'Éventé → Saint-Martin-des-Besaces → Le Bény-Bocage |
| Caen-Thury-Condé-Flers | Caen → May-sur-Orne → Grimbosq (tête de pont Orne) → Thury-Harcourt → Condé-sur-Noireau → Flers → Domfront |
| Vire-Flers-Argentan | Vire → Tinchebray → Flers → Écouché → Argentan |
| Falaise-Trun-Vimoutiers | Falaise → Morteaux-Couliboeuf → Trun → Vimoutiers → Lisieux |
| Argentan-Chambois-Vimoutiers | Argentan → Le Bourg-Saint-Léonard → Chambois → Mont-Ormel (cote 262, « Maczuga ») → Vimoutiers |
| Trun-Chambois | Trun → Saint-Lambert-sur-Dive → Gué de Moissy (« couloir de la mort ») → Chambois |
| Caen-Mézidon-St Pierre | Caen → Cagny → Mézidon → Saint-Pierre-sur-Dives → Jort → Trun |
| Alençon-Carrouges-Domfront | Alençon → Carrouges → Domfront |
| Argentan-Gacé-L'Aigle | Argentan → Gacé → L'Aigle → Évreux |
| Lisieux-Honfleur | Lisieux → Pont-l'Évêque → Honfleur |
| Côte fleurie | Ouistreham / Riva Bella → Cabourg / Dives-sur-Mer → Deauville / Trouville → Honfleur |
| Pont-l'Évêque-Rouen | Pont-l'Évêque → Pont-Audemer → Elbeuf → Rouen |
| Évreux-Rouen | Évreux → Louviers → Rouen |
| Évreux-Vernon | Évreux → Vernon |
| Côte du Bessin | Isigny-sur-Mer → Grandcamp → Vierville (Draw D-1) → Saint-Laurent (Draw E-1) → Port-en-Bessin → Arromanches (Mulberry B) → Courseulles (Juno Mike/Nan) → Saint-Aubin (Juno Nan Red) → Lion-sur-Mer → Ouistreham / Riva Bella |
| Bayeux-Port | Bayeux → Port-en-Bessin |
| Bayeux-Arromanches | Bayeux → Arromanches (Mulberry B) |
| Caen-Douvres-Courseulles | Caen → Authie → Station radar de Douvres → Courseulles (Juno Mike/Nan) |
| Caen-Ouistreham | Caen → Pegasus Bridge (Bénouville) → Ouistreham / Riva Bella |
| Caen-Troarn-Dives | Caen → Colombelles (aciéries) → Troarn → Cabourg / Dives-sur-Mer |
| Ranville-Bréville-Cabourg | Pegasus Bridge (Bénouville) → Ranville / Horsa Bridge → Bréville-les-Monts → Cabourg / Dives-sur-Mer |
| Utah-SME | Utah Beach (WN5 La Madeleine) → Sainte-Marie-du-Mont → Sainte-Mère-Église |
| Cotentin est | Saint-Vaast-la-Hougue → Quinéville → Montebourg |
| Barfleur-Cherbourg | Barfleur → Aérodrome de Maupertus → Cherbourg |

### 3.4 Terrains

| Terrain | Vitesse hors route | Visibilité | Règles |
|---|---|---|---|
| Bocage (haies) | 12 km/h | 150 – 300 m | Haies = murs de 1,5 m infranchissables sauf brèche, char « Rhino » ou bulldozer ; embuscades PSK fréquentes |
| Plaine ouverte (Caen, Argentan) | 25 km/h | 1 500 m et plus | Champs de blé (masquent l'infanterie couchée), voies ferrées en remblai |
| Marais / zone inondée | 12,6 km/h | 800 m | Moitié de la vitesse en plaine. Vitesse normale sur les chaussées. |
| Forêt | chemins seulement | 100 – 150 m | Arbres destructibles par HE ; embuscades |
| Zone accidentée (Suisse normande) | chemins seulement | 400 m | Pas de relief calculé : bloc décoratif traversé par les routes |
| Ville / bourg | 15 km/h | variable | Bâtiments destructibles, décombres = obstacles |
| Plage | 15 km/h | 2 000 m | Obstacles (hérissons tchèques, pieux, Element C), galets, mines |

Zones délimitées sur la carte :

- **Marais du Cotentin (inondés)** (marais)
- **Arrière-plage inondée d'Utah** (marais)
- **Marais de la Dives** (marais)
- **Plaine de Caen** (plaine)
- **Plaine d'Argentan-Alençon** (plaine)
- **Forêt de Cerisy** (foret)
- **Forêt d'Écouves** (foret)
- **Forêt de Gouffern** (foret)
- **Forêt de la Londe** (foret)
- **Forêt de Brotonne** (foret)
- **Bois de Bavent** (foret)
- **Forêt de Saint-Sever** (foret)
- **Forêt d'Andaine** (foret)
- **Suisse normande** (relief)
- **Bocage normand** (bocage)

## 4. Index des lieux

201 lieux, avec leur identifiant moteur, leur type, leurs coordonnées de jeu, leur secteur et leur rôle. Les lieux sont regroupés par région, du nord-ouest vers le sud-est.

### Cotentin nord

| ID | Nom | Type | X | Y | Secteur | Rôle / date |
|---|---|---|---|---|---|---|
| `CHERBOURG` | Cherbourg | Grande ville | 3010 | 28430 | B10 | Port en eau profonde, objectif stratégique n°1 US. Libéré 26-29/06. |
| `ROULE` | Fort du Roule | Batterie / point fortifié | 3490 | 28220 | B10 | Fort sur falaise dominant le port, tombe le 25/06. |
| `OCTEVILLE` | Octeville | Bourg | 2530 | 28240 | A10 | Faubourg sud-ouest, QG von Schlieben (abri souterrain). |
| `MAUPERTUS` | Aérodrome de Maupertus | Aérodrome | 5470 | 28540 | B10 | Terrain de la Luftwaffe à l'est de Cherbourg. |
| `HAGUE` | Cap de la Hague | Cote / hauteur | 760 | 29210 | A10 | Réduit allemand, liquidé le 01/07. |
| `FLAMANVILLE` | Flamanville | Village / lieu-dit | 860 | 26960 | A9 | Côte ouest, batterie côtière. |
| `BARFLEUR` | Barfleur | Bourg | 9060 | 28820 | D10 | Petit port, pointe nord-est. |
| `STVAAST` | Saint-Vaast-la-Hougue | Bourg | 8850 | 27930 | C10 | Port, îles Saint-Marcouf au large. |
| `QUINEVILLE` | Quinéville | Village / lieu-dit | 8570 | 26780 | C9 | Ligne de défense côtière, prise le 14/06. |
| `VALOGNES` | Valognes | Ville moyenne | 5560 | 26680 | B9 | Carrefour N13, ville détruite, libérée le 20/06. |
| `MONTEBOURG` | Montebourg | Bourg | 7090 | 26400 | C9 | Verrou de la N13, libéré le 19/06. |
| `CRISBECQ` | Batterie de Crisbecq | Batterie / point fortifié | 8610 | 26260 | C9 | 3 x 210 mm Skoda, tombe le 12/06. |
| `AZEVILLE` | Batterie d'Azeville | Batterie / point fortifié | 8190 | 25970 | C9 | 4 x 105 mm en casemates, tombe le 09/06. |
| `STSAUVEUR` | Saint-Sauveur-le-Vicomte | Bourg | 4520 | 24400 | B9 | Pont sur la Douve, pris par la 82nd le 16/06. |
| `BARNEVILLE` | Barneville-Carteret | Bourg | 1740 | 24270 | A9 | Atteint le 18/06 : Cotentin coupé en deux. |
| `PORTBAIL` | Portbail | Village / lieu-dit | 2160 | 22670 | A8 | Côte ouest. |

### Utah et la tête de pont aéroportée

| ID | Nom | Type | X | Y | Secteur | Rôle / date |
|---|---|---|---|---|---|---|
| `UTAH` | Utah Beach (WN5 La Madeleine) | Plage / secteur | 10430 | 25250 | D9 | Plage US VII Corps, 4th ID + 70th Tank Bn. |
| `STMARCOUF` | Îles Saint-Marcouf | Site particulier | 11000 | 26490 | D9 | Occupées à H-2 par des cavaliers US. |
| `POUPPEVILLE` | Pouppeville (Exit 1) | Village / lieu-dit | 10230 | 24230 | D9 | Sortie de chaussée, jonction 4th ID / 101st. |
| `STMDM` | Sainte-Marie-du-Mont | Village / lieu-dit | 9710 | 24100 | D9 | Village clé derrière Utah (Exit 2). |
| `BRECOURT` | Manoir de Brécourt | Site particulier | 9380 | 24500 | D9 | 4 x 105 mm détruits par Easy Co / 506th. |
| `HIESVILLE` | Hiesville (LZ E/W) | Zone de saut | 9100 | 23970 | D8 | QG 101st, zone d'atterrissage des planeurs. |
| `SME` | Sainte-Mère-Église | Bourg | 8160 | 25100 | C9 | Premier bourg libéré (505th PIR), carrefour N13. |
| `LAFIERE` | Pont de La Fière | Pont / franchissement | 7480 | 24930 | C9 | Chaussée sur le Merderet, combats 6-9/06. |
| `CHEFDUPONT` | Chef-du-Pont | Pont / franchissement | 7650 | 24330 | C9 | Second franchissement du Merderet. |
| `PICAUVILLE` | Picauville | Village / lieu-dit | 6730 | 24130 | C9 | Zone de saut 82nd, QG 91. Luftlande (Falley tué). |
| `STCOME` | Saint-Côme-du-Mont | Village / lieu-dit | 8890 | 22630 | C8 | Verrou de la route de Carentan. |
| `CARENTAN` | Carentan | Ville moyenne | 9330 | 21600 | D8 | Jonction Utah-Omaha, prise le 12/06 par la 101st. |
| `BLOODYGULCH` | Bloody Gulch (cote 30) | Site particulier | 8820 | 21170 | C8 | Contre-attaque 17. SS le 13/06, stoppée par la 2nd AD. |

### Omaha

| ID | Nom | Type | X | Y | Secteur | Rôle / date |
|---|---|---|---|---|---|---|
| `ISIGNY` | Isigny-sur-Mer | Bourg | 11780 | 22100 | D8 | Pont sur l'Aure/Vire, libéré le 09/06. |
| `MAISY` | Batterie de Maisy | Batterie / point fortifié | 12470 | 24070 | E9 | Batteries 155 et 105 mm, prises le 09/06. |
| `GRANDCAMP` | Grandcamp | Village / lieu-dit | 12830 | 24430 | E9 | Port de pêche. |
| `HOC` | Pointe du Hoc | Batterie / point fortifié | 13680 | 24700 | E9 | Falaise 30 m, 2nd Rangers, canons déplacés à l'intérieur. |
| `VIERVILLE` | Vierville (Draw D-1) | Plage / secteur | 14940 | 24240 | E9 | Omaha Dog Green, WN71-73. |
| `LESMOULINS` | Les Moulins (Draw D-3) | Plage / secteur | 15320 | 23890 | F8 | Omaha Dog Red / Easy Green, WN66-68. |
| `STLAURENT` | Saint-Laurent (Draw E-1) | Port / Mulberry | 15820 | 23730 | F8 | Omaha Easy Red, futur Mulberry A. |
| `WN62` | Colleville (Draw E-3, WN62) | Plage / secteur | 16090 | 23280 | F8 | Omaha Fox Green, WN60-62. |
| `FORMIGNY` | Formigny | Village / lieu-dit | 15200 | 22600 | F8 | Carrefour N13 derrière Omaha. |
| `TREVIERES` | Trévières | Village / lieu-dit | 15070 | 21800 | F8 | Passage de l'Aure, pris le 10/06. |
| `PORTENBESSIN` | Port-en-Bessin | Port / Mulberry | 18020 | 23030 | G8 | Port, jonction Omaha-Gold (47 RM Commando, 7-8/06). |

### Gold et Bayeux

| ID | Nom | Type | X | Y | Secteur | Rôle / date |
|---|---|---|---|---|---|---|
| `LONGUES` | Batterie de Longues-sur-Mer | Batterie / point fortifié | 19360 | 22930 | G8 | 4 x 150 mm, se rend le 07/06. |
| `ARROMANCHES` | Arromanches (Mulberry B) | Port / Mulberry | 20950 | 22800 | G8 | Port artificiel 'Port Winston'. |
| `LEHAMEL` | Le Hamel (Gold Jig) | Plage / secteur | 21750 | 22770 | H8 | WN37, 231st Bde. |
| `MONTFLEURY` | Mont-Fleury / Ver-sur-Mer | Batterie / point fortifié | 22860 | 22790 | H8 | Batterie, CSM Hollis VC (Gold King). |
| `LARIVIERE` | La Rivière (Gold King) | Plage / secteur | 23350 | 22610 | H8 | WN33, 69th Bde. |
| `CREPON` | Crépon | Village / lieu-dit | 22500 | 22000 | H8 | Axe de progression vers Bayeux. |
| `BAYEUX` | Bayeux | Ville moyenne | 19170 | 20700 | G7 | Libérée intacte le 07/06. |

### Juno

| ID | Nom | Type | X | Y | Secteur | Rôle / date |
|---|---|---|---|---|---|---|
| `COURSEULLES` | Courseulles (Juno Mike/Nan) | Plage / secteur | 24460 | 22570 | I8 | Port, 7th Cdn Bde. |
| `BERNIERES` | Bernières (Juno Nan White) | Plage / secteur | 25200 | 22630 | I8 | Queen's Own Rifles, 8th Cdn Bde. |
| `STAUBIN` | Saint-Aubin (Juno Nan Red) | Plage / secteur | 25860 | 22530 | I8 | WN27, North Shore Regt, 48 RM Cdo. |
| `DOUVRES` | Station radar de Douvres | Site particulier | 25710 | 20930 | I7 | Radar Luftwaffe fortifié, tombe le 17/06. |
| `BRETTEVILLE` | Bretteville-l'Orgueilleuse | Village / lieu-dit | 23280 | 18610 | H7 | Objectif 'Oak' sur la N13 (Regina Rifles). |
| `PUTOT` | Putot-en-Bessin | Village / lieu-dit | 22500 | 18630 | H7 | Royal Winnipeg Rifles, 8/06. |
| `NORREY` | Norrey-en-Bessin | Village / lieu-dit | 23070 | 18130 | H7 | Clocher observatoire, attaques Panther 9/06. |
| `MESNILPATRY` | Le Mesnil-Patry | Village / lieu-dit | 22500 | 18000 | H7 | 1st Hussars décimé le 11/06. |
| `ROTS` | Rots | Village / lieu-dit | 24080 | 18570 | I7 | Combats de rue 12. SS / 46 RM Cdo, 11/06. |

### Sword et la tête de pont de l'Orne

| ID | Nom | Type | X | Y | Secteur | Rôle / date |
|---|---|---|---|---|---|---|
| `LION` | Lion-sur-Mer | Village / lieu-dit | 27380 | 21570 | J8 | Point atteint par la 21. Pz le 6/06 au soir. |
| `SWORD` | Sword Queen (La Brèche) | Plage / secteur | 27860 | 21360 | J8 | 3rd British Div, 13th/18th Hussars DD. |
| `HILLMAN` | Hillman (Colleville) | Batterie / point fortifié | 27780 | 20500 | J7 | QG régiment 736, 18 bunkers, tombe le 7/06. |
| `OUISTREHAM` | Ouistreham / Riva Bella | Port / Mulberry | 28750 | 20930 | J7 | Casino fortifié pris par le Commando Kieffer. |
| `PERIERSRIDGE` | Crête de Périers-sur-le-Dan | Cote / hauteur | 27030 | 20200 | J7 | Contre-attaque 21. Pz stoppée par les Staffordshire Yeomanry. |
| `PEGASUS` | Pegasus Bridge (Bénouville) | Pont / franchissement | 28410 | 19570 | J7 | Pont sur le canal, Major Howard, 00h16. |
| `RANVILLE` | Ranville / Horsa Bridge | Pont / franchissement | 28770 | 19200 | J7 | Pont sur l'Orne, premier village libéré. |
| `MERVILLE` | Batterie de Merville | Batterie / point fortifié | 30050 | 20500 | K7 | 9th Para Bn (Otway), 4 casemates. |
| `BREVILLE` | Bréville-les-Monts | Village / lieu-dit | 29440 | 19500 | J7 | Verrou de la crête, combats 10-13/06. |
| `TROARN` | Troarn | Bourg | 30230 | 17530 | K6 | Pont sur la Dives détruit le 6/06. |
| `DIVES` | Cabourg / Dives-sur-Mer | Bourg | 31320 | 21070 | K8 | Embouchure de la Dives. |
| `LEBISEY` | Bois de Lebisey | Site particulier | 26860 | 18630 | I7 | Verrou nord de Caen, tenu jusqu'au 9/07. |
| `CAMBES` | Cambes-en-Plaine | Village / lieu-dit | 26020 | 19130 | I7 | Combats 9-11/06. |

### Caen et ses abords

| ID | Nom | Type | X | Y | Secteur | Rôle / date |
|---|---|---|---|---|---|---|
| `CAEN` | Caen | Grande ville | 26510 | 17700 | I6 | Objectif du Jour J, libérée 9/07 (nord) et 19/07 (Vaucelles). |
| `VAUCELLES` | Caen-Vaucelles (rive sud) | Bourg | 26730 | 17100 | I6 | Faubourg sud de l'Orne, libéré le 19/07. |
| `COLOMBELLES` | Colombelles (aciéries) | Site particulier | 27850 | 18170 | J7 | Hauts-fourneaux, observatoires allemands. |
| `BURON` | Buron | Village / lieu-dit | 25180 | 18650 | I7 | Combats 7/06 et 8/07. |
| `AUTHIE` | Authie | Village / lieu-dit | 24780 | 18310 | I7 | North Nova Scotia + Sherbrooke Fusiliers, 7/06. |
| `ARDENNE` | Abbaye d'Ardenne | Site particulier | 25460 | 18100 | I7 | PC Kurt Meyer (25. SS-PzGR). |
| `CARPIQUET` | Aérodrome de Carpiquet | Aérodrome | 24550 | 17500 | I6 | Hangars bétonnés, opération Windsor 4/07. |
| `STMANVIEU` | Saint-Manvieu | Village / lieu-dit | 23540 | 17500 | H6 | Ligne de départ Epsom. |
| `CHEUX` | Cheux | Village / lieu-dit | 22960 | 17000 | H6 | Embouteillage Epsom, 26/06. |
| `FONTENAY` | Fontenay-le-Pesnel | Village / lieu-dit | 21660 | 17330 | H6 | Opération Martlet 25/06. |
| `RAURAY` | Rauray | Village / lieu-dit | 22140 | 16830 | H6 | Crête, opération Martlet. |
| `TILLY` | Tilly-sur-Seulles | Bourg | 20870 | 17370 | G6 | Changea 23 fois de mains (Panzer Lehr). |
| `LINGEVRES` | Lingèvres | Village / lieu-dit | 19980 | 17270 | G6 | Duel Sherman Firefly / Panther, 14/06. |
| `HOTTOT` | Hottot-les-Bagues | Village / lieu-dit | 20350 | 16570 | G6 | Bocage, juin-juillet. |
| `TOURMAUVILLE` | Pont de Tourmauville (Odon) | Pont / franchissement | 23170 | 15870 | H6 | Pont pris intact le 27/06 (2nd Argylls). |
| `GAVRUS` | Gavrus | Village / lieu-dit | 22740 | 15530 | H6 | Pont sur l'Odon, contre-attaques 9./10. SS. |
| `BARON` | Baron-sur-Odon | Village / lieu-dit | 23970 | 15900 | H6 | Pied de la cote 112. |
| `HILL112` | Cote 112 | Cote / hauteur | 24310 | 15470 | I6 | « Celui qui tient la cote 112 tient la Normandie ». |
| `HILL113` | Cote 113 / Évrecy | Cote / hauteur | 23430 | 14830 | H5 | Opération Greenline 15/07. |
| `ETERVILLE` | Éterville | Village / lieu-dit | 25110 | 16330 | I6 | Opération Jupiter 10/07. |
| `MALTOT` | Maltot | Village / lieu-dit | 25480 | 15830 | I6 | Piège à chars, Jupiter. |
| `STMARTIN` | Saint-Martin-de-Fontenay | Village / lieu-dit | 26250 | 15770 | I6 | Puits de mine, Spring 25/07. |
| `MAYSURORNE` | May-sur-Orne | Village / lieu-dit | 26300 | 14830 | I5 | Village minier, Spring. |
| `VERRIERES` | Crête de Verrières | Cote / hauteur | 26940 | 15430 | I6 | Cote 88, objectif Atlantic/Spring. |
| `TILLYCAMP` | Tilly-la-Campagne | Village / lieu-dit | 27700 | 15170 | J6 | Point fort LSSAH, 25/07-1/08. |
| `BOURGUEBUS` | Crête de Bourguébus | Cote / hauteur | 28170 | 15570 | J6 | Objectif final Goodwood. |
| `HUBERTFOLIE` | Hubert-Folie / Bras | Village / lieu-dit | 27370 | 16030 | J6 | Atteints le 19/07. |
| `MESNILFREM` | Le Mesnil-Frémentel | Village / lieu-dit | 28210 | 16730 | J6 | Ferme fortifiée, Goodwood. |
| `CAGNY` | Cagny | Village / lieu-dit | 28880 | 16530 | J6 | Canons de 88 de Becker / von Rosen, Goodwood. |
| `FRENOUVILLE` | Frénouville | Village / lieu-dit | 29400 | 16100 | J6 | Flanc est Goodwood. |
| `EMIEVILLE` | Émiéville | Village / lieu-dit | 29440 | 17170 | J6 | Tigres sPzAbt 503 (Manneville). |

### Bessin intérieur et bocage du Calvados

| ID | Nom | Type | X | Y | Secteur | Rôle / date |
|---|---|---|---|---|---|---|
| `CERISY` | Forêt de Cerisy | Site particulier | 15170 | 17170 | F6 | Massif boisé traversé le 10-12/06. |
| `CAUMONT` | Caumont-l'Éventé | Bourg | 16970 | 14500 | F5 | Pris le 13/06 par la 1st ID, saillant. |
| `VB` | Villers-Bocage | Bourg | 20180 | 14170 | G5 | Wittmann vs 4th CLY, 13/06. |
| `P213` | Point 213 (Montbrocq) | Cote / hauteur | 20780 | 14430 | G5 | Crête à l'est de Villers-Bocage. |
| `AUNAY` | Aunay-sur-Odon | Bourg | 20700 | 12130 | G5 | Rasé par les bombardements, libéré 4/08. |
| `PINCON` | Mont Pinçon (cote 365) | Cote / hauteur | 20850 | 10810 | G4 | Point culminant, pris le 6/08 (43rd Wessex). |
| `THURY` | Thury-Harcourt | Bourg | 24100 | 11170 | I4 | Suisse normande, libéré 15/08. |
| `GRIMBOSQ` | Grimbosq (tête de pont Orne) | Pont / franchissement | 25050 | 13000 | I5 | Tête de pont 59th Div, 7-8/08. |
| `STMDB` | Saint-Martin-des-Besaces | Village / lieu-dit | 16020 | 11830 | F4 | Bluecoat, 30-31/07. |
| `SOULEUVRE` | Pont de la Souleuvre (Dickie's Bridge) | Pont / franchissement | 16100 | 10550 | F4 | Trouvé intact par les Household Cavalry 31/07. |
| `BENYBOCAGE` | Le Bény-Bocage | Village / lieu-dit | 16290 | 10070 | F4 | Libéré le 1/08. |
| `ESTRY` | Estry | Village / lieu-dit | 18130 | 9420 | G4 | Point fort 9. SS, 2-12/08. |
| `VIRE` | Vire | Ville moyenne | 15350 | 7990 | F3 | Ville détruite, libérée le 7/08 (29th ID). |
| `CONDE` | Condé-sur-Noireau | Bourg | 22400 | 8320 | H3 | Nœud routier, libéré 17/08. |
| `FLERS` | Flers | Ville moyenne | 22030 | 6040 | H3 | Libéré 17/08. |
| `TINCHEBRAY` | Tinchebray | Bourg | 18520 | 6410 | G3 | Bocage ornais. |
| `DOMFRONT` | Domfront | Bourg | 20390 | 3200 | G2 | Ville perchée, libérée 14/08. |

### Saint-Lô, Cobra et la côte ouest

| ID | Nom | Type | X | Y | Secteur | Rôle / date |
|---|---|---|---|---|---|---|
| `HILL192` | Cote 192 | Cote / hauteur | 13750 | 16100 | E6 | Observatoire sur Saint-Lô, pris le 11-12/07 (2nd ID). |
| `MARTINVILLE` | Crête de Martinville | Cote / hauteur | 12830 | 15400 | E6 | Accès est de Saint-Lô (29th ID). |
| `STLO` | Saint-Lô | Ville moyenne | 12000 | 15370 | E6 | « Capitale des ruines », prise le 18-19/07. |
| `TORIGNI` | Torigni-sur-Vire | Bourg | 13780 | 12630 | E5 | Libéré 1/08. |
| `STJEAN` | Saint-Jean-de-Daye | Village / lieu-dit | 11220 | 19200 | D7 | Franchissement Vire-Taute, 7/07. |
| `LEDESERT` | Le Dézert | Village / lieu-dit | 10740 | 18330 | D7 | Contre-attaque Panzer Lehr, 11/07. |
| `PONTHEBERT` | Pont-Hébert | Pont / franchissement | 11280 | 17000 | D6 | Pont sur la Vire. |
| `SAINTENY` | Sainteny | Village / lieu-dit | 8060 | 19600 | C7 | Isthme marécageux, juillet. |
| `PERIERS` | Périers | Bourg | 6610 | 17670 | C6 | Route Périers-Saint-Lô = ligne de départ Cobra. |
| `LACHAPELLE` | La Chapelle-en-Juger | Village / lieu-dit | 9780 | 15800 | D6 | Zone de bombardement Cobra. |
| `HEBECREVON` | Hébécrevon | Village / lieu-dit | 10740 | 15630 | D6 | Zone de bombardement Cobra. |
| `MARIGNY` | Marigny | Village / lieu-dit | 9420 | 14770 | D5 | Objectif 1st ID / 3rd AD, 27/07. |
| `STGILLES` | Saint-Gilles | Village / lieu-dit | 10630 | 15000 | D6 | Percée de la 2nd AD (CCA), 26/07. |
| `CANISY` | Canisy | Village / lieu-dit | 10570 | 14070 | D5 | Exploitation 2nd AD. |
| `MESNILHERMAN` | Le Mesnil-Herman | Village / lieu-dit | 11250 | 12230 | D5 | Carrefour pris par la 2nd AD. |
| `CERISYSALLE` | Cerisy-la-Salle | Village / lieu-dit | 8650 | 12330 | C5 | Axe sud de la percée. |
| `NDCENILLY` | Notre-Dame-de-Cenilly | Village / lieu-dit | 9270 | 11110 | D4 | Barrage 2nd AD, combats de nuit 28-29/07. |
| `RONCEY` | Roncey (poche) | Site particulier | 8180 | 11220 | C4 | Colonne allemande détruite par les P-47, 29/07. |
| `STDENIS` | Saint-Denis-le-Gast | Village / lieu-dit | 7850 | 10160 | C4 | Percée nocturne 2. SS, 29/07. |
| `PERCY` | Percy | Village / lieu-dit | 10350 | 9700 | D4 | Libéré 2/08. |
| `TESSY` | Tessy-sur-Vire | Bourg | 12430 | 10910 | E4 | Pont sur la Vire, combats 28/07-1/08. |
| `MONTCASTRE` | Mont Castre (cote 122) | Cote / hauteur | 5320 | 20430 | B7 | Forêt, 90th ID, 3-11/07. |
| `LAHAYE` | La Haye-du-Puits | Bourg | 4300 | 21170 | B8 | Libérée 8/07. |
| `LESSAY` | Lessay | Bourg | 4520 | 18770 | B7 | Libéré 27/07. |
| `COUTANCES` | Coutances | Ville moyenne | 5980 | 13070 | B5 | Libérée 28/07 (4th AD). |
| `GAVRAY` | Gavray | Village / lieu-dit | 7600 | 9550 | C4 | Ponts sur la Sienne. |
| `GRANVILLE` | Granville | Ville moyenne | 3590 | 8070 | B3 | Port, libéré 31/07 ; raid allemand depuis Jersey le 9/03/45. |
| `VILLEDIEU` | Villedieu-les-Poêles | Bourg | 9790 | 7970 | D3 | Libéré 2/08. |
| `BRECEY` | Brécey | Village / lieu-dit | 10740 | 5500 | D2 | Pont sur la Sée. |
| `AVRANCHES` | Avranches | Ville moyenne | 7480 | 4730 | C2 | Clé de la Bretagne, prise le 30-31/07 (4th AD). |
| `PONTAUBAULT` | Pont de Pontaubault | Pont / franchissement | 7530 | 3830 | C2 | Pont intact sur la Sélune, 31/07. |
| `MSM` | Mont-Saint-Michel | Site particulier | 4870 | 3790 | B2 | Repère visuel, libéré 1/08. |
| `STHILAIRE` | Saint-Hilaire-du-Harcouët | Bourg | 11980 | 2950 | D1 | Pont sur la Sélune. |

### Mortain

| ID | Nom | Type | X | Y | Secteur | Rôle / date |
|---|---|---|---|---|---|---|
| `JUVIGNY` | Juvigny-le-Tertre | Village / lieu-dit | 12900 | 4570 | E2 | Pointe de l'avancée de Lüttich. |
| `MESNILTOVE` | Le Mesnil-Tôve | Village / lieu-dit | 13670 | 4870 | E2 | 2. Pz, arrêtée le 7/08. |
| `STBARTH` | Saint-Barthélemy | Village / lieu-dit | 14170 | 4550 | E2 | 1/117th Inf, attaque 1. SS. |
| `MORTAIN` | Mortain | Bourg | 14400 | 4080 | E2 | Pris par la 2. SS le 7/08. |
| `HILL314` | Cote 314 (Mortain) | Cote / hauteur | 14900 | 3930 | E2 | « The Lost Battalion » 2/120th Inf, 7-12/08. |

### Plaine de Caen sud, Falaise, Argentan, Alençon

| ID | Nom | Type | X | Y | Secteur | Rôle / date |
|---|---|---|---|---|---|---|
| `STAIGNAN` | Saint-Aignan-de-Cramesnil | Village / lieu-dit | 28340 | 14270 | J5 | Objectif phase 1 Totalize. |
| `GAUMESNIL` | Gaumesnil | Village / lieu-dit | 27730 | 13880 | J5 | Mort de Michael Wittmann, 8/08. |
| `CINTHEAUX` | Cintheaux | Village / lieu-dit | 28110 | 13520 | J5 | Route Caen-Falaise. |
| `BRETTLAIZE` | Bretteville-sur-Laize | Village / lieu-dit | 27140 | 13000 | J5 | Vallée de la Laize. |
| `HILL195` | Cote 195 | Cote / hauteur | 28130 | 12670 | J5 | Prise de nuit par les Argylls, 10/08. |
| `HILL140` | Cote 140 / 111 (Worthington Force) | Cote / hauteur | 29400 | 12830 | J5 | BCR anéanti le 9/08. |
| `QUESNAY` | Bois de Quesnay | Site particulier | 28770 | 12500 | J5 | Verrou 12. SS / 89. ID. |
| `LAISON` | Passage de la Laison (Rouvres) | Pont / franchissement | 30530 | 11670 | K4 | Franchissement Tractable 14/08. |
| `POTIGNY` | Potigny | Village / lieu-dit | 29100 | 10960 | J4 | Cimetière polonais. |
| `HILL159` | Cote 159 (Falaise nord) | Cote / hauteur | 30090 | 9730 | K4 | Dernier observatoire avant Falaise. |
| `FALAISE` | Falaise | Ville moyenne | 30090 | 9210 | K4 | Château de Guillaume, libérée 17/08 (FMR). |
| `JORT` | Jort | Pont / franchissement | 31600 | 10890 | K4 | Gués de la Dives, Poles 14-15/08. |
| `MORTEAUX` | Morteaux-Couliboeuf | Village / lieu-dit | 31760 | 10030 | K4 | Pont sur la Dives. |
| `STPIERRE` | Saint-Pierre-sur-Dives | Bourg | 32270 | 12170 | K5 | Libéré 17/08. |
| `MEZIDON` | Mézidon | Bourg | 31710 | 14270 | K5 | Nœud ferroviaire. |
| `TRUN` | Trun | Bourg | 33060 | 8160 | L3 | Libéré 18/08 (4th Cdn Armd). |
| `STLAMBERT` | Saint-Lambert-sur-Dive | Village / lieu-dit | 33270 | 7690 | L3 | Major Currie VC (South Alberta Regt), 18-21/08. |
| `MOISSY` | Gué de Moissy (« couloir de la mort ») | Pont / franchissement | 33690 | 7380 | L3 | Passage des colonnes allemandes. |
| `CHAMBOIS` | Chambois | Village / lieu-dit | 34200 | 7260 | L3 | Jonction Polonais / 90th ID US, 19/08. |
| `ORMEL` | Mont-Ormel (cote 262, « Maczuga ») | Cote / hauteur | 34600 | 8100 | L3 | 1re DB polonaise encerclée, 19-21/08. |
| `BOURGSTL` | Le Bourg-Saint-Léonard | Village / lieu-dit | 33930 | 6410 | L3 | Crête au sud de Chambois, 90th ID. |
| `GOUFFERN` | Forêt de Gouffern | Site particulier | 33070 | 6300 | L3 | Massif boisé, couvert allemand. |
| `VIMOUTIERS` | Vimoutiers | Bourg | 35310 | 9920 | L4 | Détruit 14/06, Tigre abandonné. |
| `ARGENTAN` | Argentan | Ville moyenne | 32400 | 5950 | K2 | Limite inter-alliés, libéré 20/08 (80th ID). |
| `ECOUCHE` | Écouché | Bourg | 31010 | 5370 | K2 | 2e DB, 13/08. |
| `CARROUGES` | Carrouges | Village / lieu-dit | 30670 | 2780 | K1 | Château, 2e DB 12/08. |
| `ECOUVES` | Forêt d'Écouves | Site particulier | 32000 | 2500 | K1 | Combats 2e DB, 12-13/08. |
| `SEES` | Sées | Bourg | 34960 | 3430 | L2 | Libéré 13/08. |
| `ALENCON` | Alençon | Ville moyenne | 33890 | 530 | L1 | Libéré par la 2e DB le 12/08. |
| `GACE` | Gacé | Bourg | 36180 | 7060 | M3 | Axe de retraite. |
| `LAIGLE` | L'Aigle | Bourg | 37460 | 6410 | M3 | Libéré 23/08. |

### Pays d'Auge et Seine

| ID | Nom | Type | X | Y | Secteur | Rôle / date |
|---|---|---|---|---|---|---|
| `LISIEUX` | Lisieux | Ville moyenne | 35680 | 16370 | L6 | Basilique, libérée 22-23/08 (51st Highland). |
| `PONTLEVEQUE` | Pont-l'Évêque | Bourg | 35120 | 21000 | L8 | Franchissement de la Touques, 23-24/08. |
| `HONFLEUR` | Honfleur | Bourg | 35770 | 25470 | L9 | Libéré 25/08 (Brigade Piron). |
| `DEAUVILLE` | Deauville / Trouville | Bourg | 33670 | 23500 | L8 | Libérés 22/08 (Brigade Piron). |
| `ORBEC` | Orbec | Village / lieu-dit | 36590 | 12070 | M5 | Pays d'Auge. |
| `BERNAY` | Bernay | Bourg | 37350 | 14470 | M5 | Libéré 24/08. |
| `PONTAUDEMER` | Pont-Audemer | Bourg | 37030 | 23330 | M8 | Risle, libéré 30/08. |
| `EVREUX` | Évreux | Ville moyenne | 39490 | 12300 | N5 | Libéré 23-24/08 (US XIX Corps). |
| `LOUVIERS` | Louviers | Bourg | 39550 | 18670 | N7 | Libéré 26/08. |
| `ELBEUF` | Elbeuf | Bourg | 38930 | 21070 | M8 | Boucle de la Seine, 24-27/08. |
| `LALONDE` | Forêt de la Londe | Site particulier | 39020 | 22000 | N8 | Arrière-garde allemande, 27-29/08. |
| `ROUEN` | Rouen | Grande ville | 39290 | 25800 | N9 | Libérée 30/08 (Canadiens). |
| `VERNON` | Vernon | Bourg | 40780 | 14600 | N5 | Franchissement de la Seine (43rd Wessex), 25-28/08. |
| `MANTES` | Mantes-la-Jolie | Bourg | 41680 | 11300 | N4 | 1er franchissement de la Seine (79th ID), 19-20/08. |
| `LEHAVRE` | Le Havre | Grande ville | 34110 | 26480 | L9 | Forteresse, opération Astonia 10-12/09 (bonus). |

## 5. Gabarits des localités et des objets

| Type | Rayon d'emprise | Bâtiments | Éléments obligatoires |
|---|---|---|---|
| Grande ville (Caen, Cherbourg, Rouen, Le Havre) | 900 m | 150 – 250 | Église/cathédrale, château ou fort, gare, port si côtier, décombres selon la date |
| Ville moyenne | 450 m | 60 – 120 | Église à clocher (observatoire), place, gare, pont si rivière |
| Bourg | 250 m | 25 – 50 | Église, carrefour, mairie |
| Village / lieu-dit | 120 m | 6 – 20 | Ferme fortifiable, calvaire, vergers |
| Plage / secteur | 600 m de front | Villas, WN | Obstacles de plage, casemates, tobrouks, mur antichar, mines |
| Batterie | 200 m | 2 – 6 casemates | Abris, tranchées, Flak, barbelés, champ de mines |
| Pont | 60 m | — | Tablier destructible (charge du génie), poste de garde |
| Cote / hauteur | 300 m | Bosquet | Plateau décoratif (2 – 6 m), bonus d'observation |
| Aérodrome | 700 × 400 m | Hangars bétonnés | Piste, tour de contrôle, Flak |
| Port / Mulberry | 500 m | Quais, grues | Mulberry : jetées flottantes et caissons Phoenix en mer |

**État des villes selon la date** : Caen, Saint-Lô, Vire, Falaise, Lisieux, Valognes, Aunay-sur-Odon, Condé-sur-Noireau, Le Havre et Argentan doivent avoir une variante « ruines » (bombardements de juin à août). Bayeux reste intacte. Prévoir un drapeau ou un calvaire « libéré » quand la localité passe aux Alliés.

## 6. Catalogue des unités

### 6.1 Codes allemands (utilisés dans les missions)

| Code | Unité | Menace pour le Sherman | Arme efficace du joueur |
|---|---|---|---|
| INF | Groupe de fusiliers (8 h.) | Faible | HE, mitrailleuses |
| PZG | Groupe de Panzergrenadiers (Heer ou SS) | Faible à moyenne (Panzerfaust) | HE |
| PSK | Équipe Panzerschreck / Panzerfaust (2 h.) | Forte à moins de 150 m | Mitrailleuse, infanterie amie |
| MG | Nid de MG 42 | Nulle (bloque l'infanterie) | HE |
| MORT | Mortiers de 81 mm | Faible | HE, artillerie |
| NEB | Batterie de Nebelwerfer | Moyenne (zone) | Artillerie, aviation, raid |
| SNP | Tireur d'élite / observateur d'artillerie | Indirecte (règle le tir) | HE sur le clocher |
| PAK | Canon antichar Pak 40 (75 mm) | Forte jusqu'à 1 000 m | HE de face |
| FLAK88 | Canon de 88 mm (Flak ou Pak 43) | Très forte jusqu'à 2 000 m | Approche masquée, HE, artillerie |
| FLAK20 | Flak 38 de 20 mm (simple ou quadruple) | Faible (dangereux pour HT) | HE |
| CAS | Casemate avec canon (50 à 210 mm) | Selon calibre | HE dans l'embrasure, AVRE |
| BUNK | Bunker / tobrouk | Faible | HE, AVRE, lance-flammes |
| ART | Batterie d'obusiers ou côtière | Indirecte | Assaut direct, tir naval |
| MINE | Champ de mines | Chenille cassée | Crab, contournement |
| GOLIATH | Mine chenillée téléguidée | Forte au contact | Mitrailleuse |
| PZ4 | Panzer IV H/J | Égal | AP à moins de 1 000 m |
| PANTHER | Panther A/G | Supérieur de face | AP de flanc, Firefly |
| TIGER | Tiger I | Très supérieur | Flanc/arrière à courte portée, Firefly, aviation |
| TIGER2 | Tiger II (Königstiger) | Écrasant | Arrière, aviation |
| STUG | StuG III / StuG IV | Fort de face, pas de tourelle | Débordement |
| JPZ4 | Jagdpanzer IV | Fort de face, bas | Débordement |
| JPANTHER | Jagdpanther | Très fort | Débordement, aviation |
| BECKER | Automoteur sur châssis français (Pak 40 ou 105 mm) | Fort (canon), blindage léger | AP/HE |
| FRTANK | Char français de prise (Hotchkiss H39, Renault R35) | Faible | AP |
| HT | Semi-chenillé SdKfz 251 | Faible | AP/HE |
| AC | Automitrailleuse SdKfz 222/234 | Faible | AP/HE |
| TRUCK | Camion ou attelage (colonne) | Nulle | Mitrailleuse, HE |

### 6.2 Blindés jouables et alliés

| Code | Modèle | Rôle | Missions |
|---|---|---|---|
| M4 / M4A1 / M4A2 / M4A3 | Sherman 75 mm | Char standard (US, Commonwealth, 2e DB) | La plupart |
| M4A1(76)W | Sherman 76 mm | Meilleure perforation, HE plus faible | Bonus à partir de M28 (Cobra) |
| FIREFLY | Sherman Firefly (17-pdr) | Chasseur de chars britannique/canadien/polonais | M05, M09, M12, M13, M35, M42 |
| DD | Sherman Duplex Drive | Amphibie (jupe de flottaison, hélices) | M01 – M05 |
| CRAB | Sherman Crab (fléau) | Déminage | M16, M45 |
| RHINO | Sherman avec coupe-haies Culin | Percer les haies du bocage | M25, M28 |
| DOZER | Sherman bulldozer | Décombres, haies, obstacles | M06, M23, M25 |
| CROMWELL, CHURCHILL, CROC, AVRE, M10, ACHILLES, KANGAROO, STUART | Alliés IA | Appui | Selon missions |

**Équilibrage de référence** (ordre de grandeur, à affiner) : le 75 mm du Sherman perce un Panzer IV de face jusqu'à environ 1 000 m, un Panther seulement de flanc, un Tigre de flanc à courte distance. Le Firefly perce le Panther de face et le Tigre jusqu'à des distances moyennes. Le Sherman est rapide, fiable et a une tourelle rapide : le jeu doit récompenser le mouvement et le débordement.

### 6.3 Appuis appelables

| Code | Appui | Délai | Notes |
|---|---|---|---|
| ARTY | Barrage d'artillerie de campagne | 30 – 60 s | Zone de 150 m, risque de tir ami |
| NAV | Tir naval (cuirassés, croiseurs, destroyers) | 45 s | Missions côtières, portée 8 km depuis la côte |
| AIR | Frappe P-47 Thunderbolt ou Typhoon | 60 – 90 s | Impossible par brouillard, nuit ou pluie |
| SMOKE | Écran fumigène | 20 s | Masque ou marque une cible |
| BOMB | Bombardement lourd (scripté) | — | Goodwood, Cobra, Totalize, Tractable, Charnwood |

## 7. Ordre de bataille

### 7.1 Alliés (21st Army Group, général Montgomery)

| Armée | Corps | Grandes unités | Secteur sur la carte |
|---|---|---|---|
| 1re Armée US (Bradley, puis Hodges) | V Corps | 1st, 2nd, 29th ID | Omaha → Caumont → Saint-Lô → Vire |
| | VII Corps | 4th, 9th, 79th, 90th ID, 82nd et 101st Airborne, 2nd et 3rd Armored | Utah → Cherbourg → Cobra → Mortain |
| | VIII Corps | 79th, 83rd, 90th ID, 4th et 6th Armored | La Haye-du-Puits → Coutances → Avranches |
| | XIX Corps | 29th, 30th, 35th ID, 2nd Armored | Vire-Taute → Saint-Lô → Elbeuf |
| 3e Armée US (Patton, à partir du 1er août) | XV Corps | 5th Armored, 2e DB, 79th et 90th ID | Avranches → Alençon → Argentan → Mantes |
| 2e Armée britannique (Dempsey) | I Corps | 3rd British, 3rd Canadian, 6th Airborne, 51st Highland | Sword/Juno → Caen → Lisieux |
| | XXX Corps | 50th, 49th, 43rd Wessex, 7th Armoured, 8th Armoured Bde | Gold → Tilly → Villers-Bocage → Mont Pinçon → Vernon |
| | VIII Corps | 15th Scottish, 11th Armoured, Guards Armoured | Epsom → Goodwood → Bluecoat |
| | XII Corps | 53rd Welsh, 59th | Odon → Thury-Harcourt |
| 1re Armée canadienne (Crerar, à partir du 23 juillet) | II Canadian Corps | 2nd et 3rd Canadian ID, 4th Canadian Armoured, 1re DB polonaise | Verrières → Falaise → Chambois → Rouen |

### 7.2 Allemands (Heeresgruppe B, Rommel puis von Kluge, puis Model)

| Armée | Grandes unités | Secteur sur la carte |
|---|---|---|
| 7. Armee (Dollmann puis Hausser) | 709., 243., 91. LL, 77. ID (Cotentin) ; 352. ID (Omaha) ; 3. et 5. FJ-Div. ; 353., 275. ID ; 17. SS ; 2. SS | Cotentin, Saint-Lô, Mortain |
| Panzergruppe West / 5. Panzerarmee (Geyr von Schweppenburg puis Eberbach) | 716. ID ; 21. Pz ; 12. SS ; Panzer-Lehr ; 1. SS ; 9. et 10. SS ; 2. Pz ; 116. Pz ; sPzAbt 101, 102, 503 | Caen, Odon, Bourguébus, Falaise |
| 15. Armee (à l'est de la Dives) | 711., 346., 272. ID | Tête de pont de l'Orne, Pays d'Auge |
| Kampfgruppe Eberbach (août) | 1. SS, 2. Pz, 116. Pz, 9. Pz | Argentan, Alençon |

## 8. Chronologie et lignes de front

Les lignes de front sont tracées en pointillés sur `carte_fronts_missions.png`. Elles servent à définir, pour chaque date de mission, la zone alliée (dépôts, renforts) et la zone allemande (apparitions). Coordonnées de jeu des sommets dans le fichier JSON (`fronts`).

| Date | Événement | Front (description) |
|---|---|---|
| 6 juin | Jour J : 5 plages, 3 divisions aéroportées | Têtes de pont isolées, Caen non atteinte |
| 12 juin | Jonction Utah-Omaha à Carentan | Montebourg – Carentan – Caumont – Tilly – nord de Caen – Bréville |
| 26 – 30 juin | Chute de Cherbourg, Epsom | Cotentin pris ; saillant de l'Odon |
| 9 juillet | Charnwood : Caen nord | Orne à Caen |
| 18 – 20 juillet | Prise de Saint-Lô, Goodwood | Lessay – Saint-Lô – cote 112 – Bourguébus |
| 25 – 31 juillet | Cobra, Avranches | Rupture à l'ouest |
| 7 – 12 août | Lüttich (Mortain), Totalize | Arc Avranches – Mortain – Vire – sud de Caen |
| 13 – 16 août | Arrêt devant Argentan, Tractable | Poche de Falaise formée |
| 19 – 21 août | Chambois, Mont-Ormel : fermeture | Poche fermée |
| 19 – 30 août | Mantes, Vernon, Elbeuf, Rouen | Seine atteinte et franchie |

## 9. Campagne : les 45 missions

### 9.1 Tableau de synthèse

| N° | Mission | Date | Joueur | Départ (X ; Y) | Secteur | Difficulté | Durée |
|---|---|---|---|---|---|---|---|
| M01 | Utah Beach | 6 juin 1944, H = 06h30 | 70th Tank Battalion (US), Cie B – Sherman DD | (11 530 ; 25 250) | D9 | ★★ | 25 min |
| M02 | Omaha Beach – Bloody Omaha | 6 juin 1944, H = 06h30 | 743rd Tank Battalion (US), Cie C – Sherman débarqué par LCT (Dog Green) | (15 240 ; 25 140) | F9 | ★★★★★ | 45 min |
| M03 | Gold Beach – King Sector | 6 juin 1944, H = 07h25 | 4th/7th Royal Dragoon Guards (8th Armoured Bde) – Sherman DD | (23 350 ; 23 510) | H8 | ★★★ | 35 min |
| M04 | Juno Beach – Objectif Oak | 6 juin 1944, H = 07h45 | 1st Hussars (6th Canadian Armoured Regiment) – Sherman DD | (24 460 ; 23 470) | I8 | ★★★ | 35 min |
| M05 | Sword Beach et la crête de Périers | 6 juin 1944, H = 07h25 | Staffordshire Yeomanry (27th Armoured Bde) – Sherman Firefly | (27 860 ; 22 260) | J8 | ★★★★ | 40 min |
| M06 | Sainte-Mère-Église et le pont de La Fière | 7 – 9 juin 1944 | 746th Tank Battalion (US) – Sherman M4 | (8 460 ; 24 700) | C9 | ★★★ | 35 min |
| M07 | Authie – Buron : la Hitlerjugend frappe | 7 juin 1944 | Sherbrooke Fusiliers (27th Canadian Armoured Regiment) – Sherman | (25 180 ; 19 250) | I7 | ★★★★ | 30 min |
| M08 | Pointe du Hoc et batterie de Maisy | 7 – 9 juin 1944 | 743rd Tank Battalion (US) – Sherman M4 | (14 640 ; 23 990) | E8 | ★★★ | 30 min |
| M09 | Norrey, Bretteville et Le Mesnil-Patry | 8 – 11 juin 1944 | 1st Hussars (6th Canadian Armoured Regiment) – Sherman Firefly | (23 070 ; 18 530) | H7 | ★★★★ | 35 min |
| M10 | Bréville – le verrou de la tête de pont aéroportée | 10 – 12 juin 1944 | 13th/18th Royal Hussars – Sherman | (28 770 ; 19 500) | J7 | ★★★ | 25 min |
| M11 | Carentan et Bloody Gulch | 12 – 13 juin 1944 | 66th Armored Regiment, 2nd Armored Division (US) – Sherman M4 | (9 730 ; 22 000) | D8 | ★★★★ | 30 min |
| M12 | Villers-Bocage | 13 juin 1944 | 4th County of London Yeomanry (22nd Armoured Bde, 7th Armoured Div.) – Sherman Firefly | (19 580 ; 14 470) | G5 | ★★★★★ | 35 min |
| M13 | Lingèvres et Tilly-sur-Seulles | 14 – 19 juin 1944 | 4th/7th Royal Dragoon Guards – Sherman Firefly | (19 580 ; 17 770) | G6 | ★★★★ | 30 min |
| M14 | Batteries du Cotentin et route de Valognes | 9 – 20 juin 1944 | 746th Tank Battalion (US) – Sherman M4 | (8 360 ; 25 600) | C9 | ★★★ | 35 min |
| M15 | Couper le Cotentin | 14 – 18 juin 1944 | Sherman M4 en appui de la 9th Infantry Division (US) | (6 630 ; 24 430) | C9 | ★★ | 25 min |
| M16 | La station radar de Douvres | 17 juin 1944 | 22nd Dragoons (79th Armoured Div.) – Sherman Crab (fléau de déminage) | (25 710 ; 21 730) | I8 | ★★★ | 25 min |
| M17 | Festung Cherbourg | 21 – 29 juin 1944 | 70th Tank Battalion (US) – Sherman M4A1 | (5 860 ; 27 180) | B10 | ★★★★★ | 45 min |
| M18 | Martlet – Fontenay et Rauray | 25 juin 1944 | 24th Lancers (8th Armoured Bde) – Sherman | (21 660 ; 17 930) | H6 | ★★★ | 25 min |
| M19 | Epsom – l'Odon et la cote 112 | 26 – 30 juin 1944 | 23rd Hussars (29th Armoured Bde, 11th Armoured Div.) – Sherman | (23 540 ; 18 000) | H7 | ★★★★★ | 45 min |
| M20 | La Haye-du-Puits et le Mont Castre | 3 – 11 juillet 1944 | 712th Tank Battalion (US) – Sherman M4 | (4 600 ; 21 870) | B8 | ★★★★ | 35 min |
| M21 | Windsor – Aérodrome de Carpiquet | 4 juillet 1944 | Fort Garry Horse (10th Canadian Armoured Regiment) – Sherman | (23 850 ; 17 800) | H6 | ★★★★ | 30 min |
| M22 | Vire-Taute et Le Dézert | 7 – 11 juillet 1944 | 743rd Tank Battalion (US) – Sherman M4 | (11 520 ; 19 600) | D7 | ★★★★ | 30 min |
| M23 | Charnwood – Caen nord | 8 – 9 juillet 1944 | Sherbrooke Fusiliers (27th Canadian Armoured Regiment) – Sherman | (24 730 ; 19 300) | I7 | ★★★★ | 40 min |
| M24 | Jupiter – Cote 112 et Maltot | 10 – 11 juillet 1944 | Royal Scots Greys (4th Armoured Bde) – Sherman | (24 170 ; 16 500) | I6 | ★★★★★ | 40 min |
| M25 | Cote 192 et Saint-Lô | 11 – 19 juillet 1944 | 741st Tank Battalion (cote 192) puis 747th Tank Battalion (Saint-Lô) (US) – Sherman | (14 050 ; 16 800) | E6 | ★★★★ | 40 min |
| M26 | Goodwood – la chevauchée des blindés | 18 – 20 juillet 1944 | 2nd Fife and Forfar Yeomanry (29th Armoured Bde, 11th Armoured Div.) – Sherman | (29 070 ; 18 800) | J7 | ★★★★★ | 45 min |
| M27 | Atlantic et Spring – la crête de Verrières | 18 – 25 juillet 1944 | 2nd Canadian Armoured Brigade – Sherman | (26 050 ; 16 270) | I6 | ★★★★★ | 35 min |
| M28 | Cobra – la percée | 25 – 27 juillet 1944 | 66th Armored Regiment, CCA 2nd Armored Division (US) – Sherman équipé « Rhino » | (10 740 ; 16 530) | D6 | ★★★★ | 40 min |
| M29 | La poche de Roncey et la nuit de Saint-Denis-le-Gast | 28 – 30 juillet 1944 | 2nd Armored Division (US) – Sherman M4 | (9 570 ; 11 110) | D4 | ★★★★ | 30 min |
| M30 | Avranches et le pont de Pontaubault | 30 – 31 juillet 1944 | 4th Armored Division (US), Combat Command B – Sherman M4A1 | (5 980 ; 12 670) | B5 | ★★★ | 30 min |
| M31 | Bluecoat – le pont de la Souleuvre | 30 juillet – 2 août 1944 | 23rd Hussars (11th Armoured Div.) – Sherman | (16 970 ; 14 100) | F5 | ★★★★ | 35 min |
| M32 | Mont Pinçon | 5 – 6 août 1944 | 13th/18th Royal Hussars – Sherman | (20 900 ; 11 830) | G4 | ★★★★ | 25 min |
| M33 | Vire | 2 – 7 août 1944 | 747th Tank Battalion (US) – Sherman M4 | (13 780 ; 12 330) | E5 | ★★★ | 25 min |
| M34 | Lüttich – Mortain et la cote 314 | 7 – 12 août 1944 | 743rd Tank Battalion (US) – Sherman M4 | (12 400 ; 4 570) | E2 | ★★★★★ | 40 min |
| M35 | Totalize – l'attaque de nuit et la fin de Wittmann | 7 – 8 août 1944 | 1st Northamptonshire Yeomanry (33rd Armoured Bde) – Sherman Firefly | (27 370 ; 16 330) | J6 | ★★★★★ | 35 min |
| M36 | Worthington Force et la cote 195 | 9 – 10 août 1944 | British Columbia Regiment (28th Canadian Armoured Regiment) – Sherman | (28 310 ; 13 720) | J5 | ★★★★★ | 30 min |
| M37 | La 2e DB : Alençon, Écouves, Écouché | 11 – 13 août 1944 | 501e Régiment de chars de combat, 2e Division blindée – Sherman M4A2 | (33 890 ; 180) | L1 | ★★★★ | 40 min |
| M38 | Tractable et Falaise | 14 – 17 août 1944 | Governor General's Foot Guards (4th Canadian Armoured Div.) – Sherman | (28 130 ; 12 970) | J5 | ★★★★ | 40 min |
| M39 | Saint-Lambert-sur-Dive | 18 – 21 août 1944 | South Alberta Regiment (29th Canadian Armoured Reconnaissance Regiment) – Sherman | (33 260 ; 8 260) | L3 | ★★★★★ | 40 min |
| M40 | Chambois et le Mont-Ormel (« Maczuga ») | 18 – 21 août 1944 | 2e Régiment blindé, 1re Division blindée polonaise – Sherman | (34 900 ; 8 500) | L3 | ★★★★★ | 45 min |
| M41 | Mantes – premier franchissement de la Seine | 19 – 20 août 1944 | 749th Tank Battalion (US) – Sherman M4 | (41 180 ; 11 100) | N4 | ★★ | 20 min |
| M42 | Poursuite : Lisieux et la Touques | 17 – 24 août 1944 | 5th Royal Inniskilling Dragoon Guards (7th Armoured Div.) – Sherman Firefly | (32 010 ; 14 270) | K5 | ★★★ | 30 min |
| M43 | Vernon – franchissement de la Seine | 25 – 28 août 1944 | 4th/7th Royal Dragoon Guards (8th Armoured Bde) – Sherman | (40 280 ; 14 300) | N5 | ★★★ | 30 min |
| M44 | Elbeuf, la forêt de la Londe et Rouen | 24 – 30 août 1944 | 2nd Armored Division (US) à Elbeuf, puis 2nd Canadian Armoured Bde – Sherman | (38 430 ; 20 770) | M7 | ★★★★ | 40 min |
| M45 | Bonus – Forteresse du Havre | 10 – 12 septembre 1944 | 30th Armoured Brigade (79th Armoured Div.) – Sherman Crab | (35 010 ; 26 980) | L9 | ★★★★★ | 45 min |

**Légende des objectifs** : P = principal (obligatoire pour la victoire), S = secondaire (score, déblocages). Les positions sont celles du centre de l'objectif ; les groupes ennemis apparaissent dans un rayon de 80 m autour de la position indiquée. Les effectifs « en jeu » sont donnés pour le niveau Normal (Facile : ×0,7 ; Difficile : ×1,3, arrondis).

### Phase 1 – Jour J (6 juin 1944)

#### M01 – Utah Beach

- **Date** : 6 juin 1944, H = 06h30 · **Opération** : Neptune – Utah
- **Char du joueur** : 70th Tank Battalion (US), Cie B – Sherman DD
- **Départ** : (11 530 ; 25 250), secteur D9 · **Emprise** : X 8880 – 12030, Y 23600 – 25870
- **Difficulté** : ★★☆☆☆ · **Durée visée** : 25 min

**Contexte historique.** Le courant a déporté la vague d'assaut d'environ 1,8 km au sud de la plage prévue : on débarque face au WN5 de La Madeleine. Le brigadier général Theodore Roosevelt Jr. décide de « commencer la guerre ici ». Il faut ouvrir les chaussées qui traversent les marais inondés pour rejoindre les parachutistes de la 101st Airborne.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Nager jusqu'à la plage et réduire le WN5 (casemate 88 mm, 2 × 50 mm, tourelle sur tobrouk) | (10 430 ; 25 250) | D9 |
| P | Ouvrir la chaussée n°1 et faire la jonction avec la 101st à Pouppeville | (10 230 ; 24 230) | D9 |
| P | Ouvrir la chaussée n°2 vers Sainte-Marie-du-Mont | (9 710 ; 24 100) | D9 |
| S | Détruire la batterie de 105 mm du manoir de Brécourt (appui à Easy Co / 506th PIR) | (9 380 ; 24 500) | D9 |
| S | Neutraliser les Goliath avant qu'ils n'atteignent les LCT | (10 280 ; 25 000) | D9 |

**Forces alliées**

- Historique : 4th Infantry Division (8th et 22nd Inf. Regt), 70th Tank Bn : env. 23 250 hommes débarqués le 6 juin ; pertes ≈ 200. 101st Airborne largués dans la nuit (DZ A, C, D).
- En jeu : Joueur + 3 Sherman DD ; 6 groupes INF-US ; 2 équipes du génie (démolition) ; tir naval (USS Nevada) : 2 appels.

**Forces ennemies**

- Historique : 709. Infanterie-Division (919. Grenadier-Regiment), unités de qualité moyenne, incluant des Ost-Bataillone. WN5 : environ 75 hommes (Lt Jahnke).

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| 1 × CAS 88 mm (tir en enfilade le long de la plage) | (10 430 ; 25 370) | D9 | statique |
| 2 × CAS 50 mm + 1 × BUNK (tourelle Renault FT) | (10 470 ; 25 090) | D9 | statique |
| 3 × MG + 4 × INF | (10 230 ; 25 250) | D9 | défense |
| 3 × GOLIATH | (10 280 ; 24 950) | D9 | lancés à H+5 min vers les LCT |
| 1 × PAK + 2 × INF (sortie de chaussée n°2) | (9 970 ; 24 180) | D9 | embuscade |
| 1 × MG + 3 × INF (91. Luftlande-Div) | (10 130 ; 24 150) | D9 | défense |
| 4 × ART leFH 18 105 mm | (9 380 ; 24 500) | D9 | tir indirect sur la plage toutes les 90 s |
| 1 × SNP (clocher) | (9 710 ; 24 100) | D9 | observateur d'artillerie : le tuer arrête les tirs de Brécourt |

**Déclencheurs et événements** : H+0 : mise à l'eau des DD à 2 700 m (jauge de flottabilité) ; H+5 min : lancement des Goliath ; Jonction à Pouppeville : arrivée de 4 groupes PARA alliés ; Brécourt détruit : l'artillerie sur la plage cesse.

**Victoire** : WN5 détruit + chaussées 1 et 2 ouvertes. · **Défaite** : Peloton perdu ou plus de 2 LCT coulés par les Goliath.

*Notes de conception* : Mission d'apprentissage (déplacement amphibie, tir HE contre casemate, coopération infanterie). Dans les marais de l’arrière-plage, les chaussées permettent de conserver sa vitesse.

#### M02 – Omaha Beach – Bloody Omaha

- **Date** : 6 juin 1944, H = 06h30 · **Opération** : Neptune – Omaha
- **Char du joueur** : 743rd Tank Battalion (US), Cie C – Sherman débarqué par LCT (Dog Green)
- **Départ** : (15 240 ; 25 140), secteur F9 · **Emprise** : X 14260 – 16790, Y 22250 – 25640
- **Difficulté** : ★★★★★ · **Durée visée** : 45 min

**Contexte historique.** Les Sherman DD du 741st ont presque tous coulé ; le 743rd est débarqué directement sur le sable. La plage est enfilée par 14 Widerstandsnester. Les ravins (draws) sont les seules sorties pour les blindés : il faut les ouvrir un par un sous le feu.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Détruire la casemate 88 mm du WN72 qui enfile Dog Green | (15 020 ; 24 340) | F9 |
| P | Ouvrir le draw D-1 (mur antichar détruit par le génie) et atteindre Vierville | (14 940 ; 24 240) | E9 |
| P | Réduire le WN65 (casemate 50 mm) et ouvrir le draw E-1 | (15 820 ; 23 730) | F8 |
| S | Ouvrir le draw D-3 des Moulins (WN66, WN68) | (15 320 ; 23 890) | F8 |
| S | Neutraliser le WN62 et la casemate 88 mm du WN61 (Fox Green) | (16 090 ; 23 280) | F8 |
| S | Atteindre Colleville et Saint-Laurent à la nuit | (15 940 ; 23 350) | F8 |

**Forces alliées**

- Historique : 1st Infantry Division et 29th Infantry Division (116th RCT), 2nd et 5th Rangers, 741st et 743rd Tank Bn : env. 34 000 hommes ; pertes du 6 juin ≈ 2 400 (estimations jusqu'à plus de 4 000).
- En jeu : Joueur + 5 Sherman ; 12 groupes INF-US (moral bas au début) ; 3 équipes du génie ; tir naval des destroyers (4 appels, cible marquée).

**Forces ennemies**

- Historique : 352. Infanterie-Division (916. GR) et éléments du 726. GR (716. ID) : environ 1 100 défenseurs dans les points d'appui, artillerie divisionnaire en arrière.

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| 1 × CAS 88 mm (WN72) | (15 020 ; 24 340) | F9 | enfilade vers l'est |
| 2 × MG + 2 × MORT (WN71/73) | (14 760 ; 24 300) | E9 | statique |
| 2 × MG + 1 × BUNK 50 mm + 3 × INF (WN66/68) | (15 320 ; 23 950) | F8 | statique |
| 1 × CAS 50 mm (WN65) + 2 × MG | (15 760 ; 23 730) | F8 | enfilade vers l'ouest |
| 2 × CAS 75 mm + 3 × MG (WN62) | (16 090 ; 23 370) | F8 | statique |
| 1 × CAS 88 mm (WN61) | (16 290 ; 23 340) | F8 | statique |
| 1 × NEB (batterie) | (15 200 ; 22 750) | F8 | tir indirect toutes les 2 min |
| 6 × INF + 2 × MG (villages) | (15 820 ; 23 330) | F8 | défense des villages |
| MINE + obstacles (hérissons, Element C) | (15 820 ; 23 770) | F8 | zone de marée (estran) |

**Déclencheurs et événements** : H+0 à H+15 : marée montante, la zone praticable se réduit ; Draw D-1 ouvert : renfort de 3 Sherman ; H+25 : feu des destroyers au ras de la plage (bonus si cibles marquées).

**Victoire** : Deux draws ouverts et un village atteint. · **Défaite** : Peloton perdu ou aucune sortie ouverte à H+35.

*Notes de conception* : Mission phare. Bandes de galets infranchissables hors brèches. Marquer les cibles navales au canon (fumigène) est la mécanique clé.

#### M03 – Gold Beach – King Sector

- **Date** : 6 juin 1944, H = 07h25 · **Opération** : Neptune – Gold
- **Char du joueur** : 4th/7th Royal Dragoon Guards (8th Armoured Bde) – Sherman DD
- **Départ** : (23 350 ; 23 510), secteur H8 · **Emprise** : X 18970 – 24050, Y 20450 – 24010
- **Difficulté** : ★★★☆☆ · **Durée visée** : 35 min

**Contexte historique.** La 50th (Northumbrian) Division débarque sur Gold. À King, la 69th Brigade doit enlever La Rivière et la batterie de Mont-Fleury, puis pousser vers Crépon et la N13. Le CSM Stanley Hollis y gagnera la seule Victoria Cross du Jour J.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Détruire la casemate 88 mm du WN33 à La Rivière | (23 350 ; 22 610) | H8 |
| P | Neutraliser la batterie de Mont-Fleury (4 canons de 122 mm) | (22 860 ; 22 790) | H8 |
| P | Prendre Crépon et repousser la contre-attaque du Kampfgruppe Meyer | (22 500 ; 22 000) | H8 |
| S | Réduire le WN37 du Hamel (casemate 75 mm) – appui à la 231st Bde | (21 750 ; 22 770) | H8 |
| S | Atteindre la N13 aux abords de Bayeux | (19 470 ; 20 950) | G7 |

**Forces alliées**

- Historique : 50th Northumbrian Division, 8th Armoured Brigade, 47 RM Commando : env. 25 000 hommes ; pertes ≈ 400.
- En jeu : Joueur + 3 Sherman DD + 1 AVRE (pétard) + 1 Crab ; 8 groupes INF-UK.

**Forces ennemies**

- Historique : 716. ID (726. GR, Ost-Bataillon 441) sur la côte ; Kampfgruppe Meyer (352. ID) avec canons d'assaut en contre-attaque l'après-midi.

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| 1 × CAS 88 mm + 2 × MG + 4 × INF (WN33) | (23 350 ; 22 670) | H8 | statique |
| 4 × ART 122 mm + 3 × INF | (22 860 ; 22 710) | H8 | statique |
| 1 × CAS 75 mm + 2 × MG (WN37) | (21 750 ; 22 830) | H8 | statique |
| 2 × MG + 2 × INF | (22 500 ; 22 000) | H8 | défense |
| 3 × STUG + 6 × INF (KG Meyer) | (23 000 ; 21 550) | H8 | contre-attaque à H+20 min |
| MINE | (23 550 ; 22 460) | H8 | statique |

**Déclencheurs et événements** : Mont-Fleury neutralisé : la plage n'est plus bombardée ; H+20 : arrivée du KG Meyer depuis le sud-est.

**Victoire** : WN33 + Mont-Fleury + Crépon tenus. · **Défaite** : Peloton perdu ou Crépon perdu.

*Notes de conception* : Introduit l'AVRE allié (à escorter jusqu'à la casemate) et le Crab (déminage).

#### M04 – Juno Beach – Objectif Oak

- **Date** : 6 juin 1944, H = 07h45 · **Opération** : Neptune – Juno
- **Char du joueur** : 1st Hussars (6th Canadian Armoured Regiment) – Sherman DD
- **Départ** : (24 460 ; 23 470), secteur I8 · **Emprise** : X 22780 – 26460, Y 17860 – 23970
- **Difficulté** : ★★★☆☆ · **Durée visée** : 35 min

**Contexte historique.** La 3rd Canadian Division débarque à Courseulles, Bernières et Saint-Aubin. Un peloton du 1st Hussars sera la seule unité alliée à atteindre sa ligne d'objectif finale du Jour J, sur la voie ferrée près de la N13.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Nettoyer le WN31 de Courseulles (casemates 88 et 75 mm) | (24 460 ; 22 570) | I8 |
| P | Appuyer le Queen's Own Rifles à Bernières (WN28) | (25 200 ; 22 630) | I8 |
| P | Atteindre la ligne « Oak » à Bretteville-l'Orgueilleuse | (23 280 ; 18 610) | H7 |
| S | Réduire le WN27 de Saint-Aubin (canon 50 mm) | (25 860 ; 22 530) | I8 |
| S | Reconnaître la station radar de Douvres (ne pas l'attaquer : cible de M16) | (25 710 ; 20 930) | I7 |

**Forces alliées**

- Historique : 3rd Canadian Infantry Division, 2nd Canadian Armoured Brigade, 48 RM Commando : env. 21 400 hommes ; pertes ≈ 1 000.
- En jeu : Joueur + 3 Sherman DD ; 8 groupes INF-CA ; 1 AVRE.

**Forces ennemies**

- Historique : 716. ID (736. GR, II. Bataillon) : un bataillon étalé sur 9 km de côte.

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| 1 × CAS 88 mm + 1 × CAS 75 mm + 3 × MG + 6 × INF | (24 460 ; 22 640) | I8 | statique |
| 1 × PAK 50 mm + 2 × MG + 4 × INF | (25 200 ; 22 690) | I8 | statique |
| 1 × CAS 50 mm + 2 × MG + 3 × INF | (25 860 ; 22 590) | I8 | statique |
| 2 × PAK + 4 × INF | (23 280 ; 18 910) | H7 | embuscade le long de la route |
| 2 × MG + 3 × INF (château de Tailleville) | (25 960 ; 21 180) | I8 | défense |
| 2 × PZ4 (21. Pz, patrouille) | (23 580 ; 18 360) | H7 | patrouille à H+25 |

**Déclencheurs et événements** : Courseulles nettoyé : la marée libère la route vers Reviers ; H+25 : patrouille de Panzer IV en approche.

**Victoire** : Bretteville atteinte avec au moins 2 chars. · **Défaite** : Moins de deux chars survivants.

*Notes de conception* : Mission de vitesse : bonus de score selon le temps pour atteindre Oak.

#### M05 – Sword Beach et la crête de Périers

- **Date** : 6 juin 1944, H = 07h25 · **Opération** : Neptune – Sword
- **Char du joueur** : Staffordshire Yeomanry (27th Armoured Bde) – Sherman Firefly
- **Départ** : (27 860 ; 22 260), secteur J8 · **Emprise** : X 26530 – 29250, Y 18800 – 22760
- **Difficulté** : ★★★★☆ · **Durée visée** : 40 min

**Contexte historique.** La 3rd British Division doit prendre Caen le soir même. À 16 h, la 21. Panzer-Division contre-attaque vers la mer : sur la crête de Périers, les Firefly des Staffordshire Yeomanry l'arrêtent. Une colonne allemande atteint pourtant Lion-sur-Mer par le trou entre Juno et Sword.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Débarquer et réduire le point d'appui « Cod » (WN20) à La Brèche | (27 860 ; 21 360) | J8 |
| P | Réduire le Hillman avec le 1st Suffolk (18 bunkers) | (27 780 ; 20 500) | J7 |
| P | Tenir la crête de Périers contre la 21. Panzer-Division | (27 030 ; 20 200) | J7 |
| S | Appuyer le Commando Kieffer au casino de Riva Bella | (28 750 ; 20 930) | J7 |
| S | Faire la jonction avec la 6th Airborne à Pegasus Bridge | (28 410 ; 19 570) | J7 |
| S | Intercepter la colonne qui file vers Lion-sur-Mer | (27 380 ; 21 570) | J8 |

**Forces alliées**

- Historique : 3rd British Division, 27th Armoured Brigade, 1st Special Service Brigade (Lovat), Commando n°4 dont les 177 Français de Kieffer : env. 29 000 hommes.
- En jeu : Joueur + 2 Firefly + 2 Sherman DD ; 8 groupes INF-UK ; 2 groupes COMMANDO-FR ; 1 AVRE.

**Forces ennemies**

- Historique : 716. ID (736. GR) ; 21. Panzer-Division (Kampfgruppe Oppeln, Panzer-Regiment 22) : env. 50 Panzer IV engagés en contre-attaque.

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| 1 × CAS 75 mm + 1 × PAK 50 mm + 2 × MG + 6 × INF (Cod) | (27 860 ; 21 420) | J8 | statique |
| 3 × BUNK + 3 × MG + 6 × INF (Hillman) | (27 780 ; 20 500) | J7 | statique |
| 1 × CAS 155 mm + 2 × MG (casino) | (28 750 ; 21 010) | J8 | statique |
| 6 × PZ4 + 2 × PZG (vague 1) | (27 030 ; 19 300) | J7 | assaut vers la crête à H+20 |
| 4 × PZ4 + 4 × HT (vague 2) | (27 680 ; 20 770) | J7 | percée vers la mer à H+28 |
| 2 × PAK + 3 × INF (Biéville) | (27 280 ; 19 750) | J7 | embuscade |

**Déclencheurs et événements** : Hillman pris : ordre de monter sur la crête ; H+20 : contre-attaque de la 21. Pz ; Retour des planeurs (vague du soir) : la colonne de Lion se replie.

**Victoire** : Crête tenue jusqu'à H+35 et Hillman pris. · **Défaite** : Peloton perdu ou 4 PZ4 atteignent la plage.

*Notes de conception* : Première rencontre blindée : tir à longue distance du Firefly (17-pdr) sur plaine découverte.

### Phase 2 – La tête de pont (7 – 30 juin 1944)

#### M06 – Sainte-Mère-Église et le pont de La Fière

- **Date** : 7 – 9 juin 1944 · **Opération** : Tête de pont Utah
- **Char du joueur** : 746th Tank Battalion (US) – Sherman M4
- **Départ** : (8 460 ; 24 700), secteur C9 · **Emprise** : X 6530 – 8960, Y 23830 – 26500
- **Difficulté** : ★★★☆☆ · **Durée visée** : 35 min

**Contexte historique.** Sainte-Mère-Église, tenue par le 505th PIR, est contre-attaquée par le nord le 7 juin. À l'ouest, le pont de La Fière sur le Merderet est le seul passage vers les parachutistes isolés de la 82nd : le 9 juin, le 325th Glider Infantry s'élance sur la chaussée.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Repousser la contre-attaque nord (canons d'assaut, 1058. GR) | (8 160 ; 25 700) | C9 |
| P | Appuyer le franchissement de la chaussée de La Fière | (7 480 ; 24 930) | C9 |
| S | Détruire les chars français de prise de la Pz.-Ersatz-Abt. 100 | (7 080 ; 24 930) | C9 |
| S | Dégager Chef-du-Pont | (7 650 ; 24 330) | C9 |

**Forces alliées**

- Historique : 82nd Airborne (505th, 507th, 508th PIR, 325th GIR), 746th Tank Bn.
- En jeu : Joueur + 2 Sherman ; 8 groupes PARA ; 2 canons antichars 57 mm.

**Forces ennemies**

- Historique : 1058. GR (91. Luftlande-Div), Sturm-Abteilung AOK 7 (StuG III), Panzer-Ersatz-Abteilung 100 (chars Hotchkiss/Renault de prise).

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| 3 × STUG + 6 × INF | (8 160 ; 26 000) | C9 | attaque par la N13 nord |
| 2 × MORT + 1 × MG | (7 860 ; 25 800) | C9 | statique |
| 4 × FRTANK (H39/R35) | (7 030 ; 24 930) | C9 | contre-attaque sur la chaussée |
| 3 × MG + 6 × INF + 1 × PAK | (7 130 ; 24 990) | C9 | défense rive ouest |
| 2 × MG + 3 × INF | (7 500 ; 24 330) | C9 | statique |

**Déclencheurs et événements** : Vague nord repoussée : ordre de rejoindre La Fière ; Assaut de la chaussée : les PARA avancent sous fumigènes.

**Victoire** : SME tenue et tête de pont établie sur la rive ouest du Merderet. · **Défaite** : SME reprise ou peloton perdu.

*Notes de conception* : Chaussée de La Fière : 500 m de long, un seul char de front ; un char détruit la bloque (à pousser au dozer).

#### M07 – Authie – Buron : la Hitlerjugend frappe

- **Date** : 7 juin 1944 · **Opération** : Avance vers Carpiquet
- **Char du joueur** : Sherbrooke Fusiliers (27th Canadian Armoured Regiment) – Sherman
- **Départ** : (25 180 ; 19 250), secteur I7 · **Emprise** : X 24280 – 26260, Y 17200 – 19850
- **Difficulté** : ★★★★☆ · **Durée visée** : 30 min

**Contexte historique.** Le 9th Canadian Brigade avance vers l'aérodrome de Carpiquet. Depuis l'abbaye d'Ardenne, Kurt Meyer observe la colonne et lance ses Panzergrenadiers et les Panzer IV de la 12. SS dans son flanc. Les Canadiens doivent se replier sur Les Buissons.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Atteindre Authie avec les North Nova Scotia Highlanders | (24 780 ; 18 310) | I7 |
| P | Survivre à la contre-attaque et se replier sur Les Buissons | (25 180 ; 19 350) | I7 |
| P | Détruire au moins 6 Panzer IV | (25 310 ; 17 850) | I6 |
| S | Tenir Buron jusqu'à l'arrivée des renforts | (25 180 ; 18 650) | I7 |

**Forces alliées**

- Historique : 9th Canadian Infantry Brigade, 27th Armoured Regiment.
- En jeu : Joueur + 4 Sherman ; 6 groupes INF-CA ; 2 Carriers.

**Forces ennemies**

- Historique : 12. SS-Panzer-Division « Hitlerjugend » : 25. SS-PzGr-Regiment et II./SS-Pz-Regt 12 (Panzer IV).

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| 4 × PZG + 2 × MG | (24 780 ; 18 110) | I7 | défense puis assaut |
| 5 × PZ4 | (25 310 ; 17 850) | I6 | contre-attaque à H+8 |
| 4 × PZ4 | (24 850 ; 17 700) | I6 | attaque de flanc à H+12 |
| 2 × PAK | (25 560 ; 18 100) | I7 | tir depuis le mur d'enceinte |
| 1 × ART (batterie 105) | (25 760 ; 17 700) | I6 | tir indirect |

**Déclencheurs et événements** : Authie atteinte : déclenchement de la contre-attaque ; H+20 : arrivée des renforts aux Buissons.

**Victoire** : Ligne des Buissons tenue avec au moins 6 PZ4 détruits. · **Défaite** : Peloton perdu ou Les Buissons tombent.

*Notes de conception* : Site mémoriel de l'abbaye d'Ardenne (exécution de prisonniers canadiens) : à traiter comme lieu à ne pas détruire, avec plaque commémorative en jeu.

#### M08 – Pointe du Hoc et batterie de Maisy

- **Date** : 7 – 9 juin 1944 · **Opération** : Relève des Rangers
- **Char du joueur** : 743rd Tank Battalion (US) – Sherman M4
- **Départ** : (14 640 ; 23 990), secteur E8 · **Emprise** : X 11970 – 15140, Y 23470 – 25200
- **Difficulté** : ★★★☆☆ · **Durée visée** : 30 min

**Contexte historique.** Le 2nd Ranger Battalion tient la Pointe du Hoc depuis le 6 juin, réduit à moins d'une centaine d'hommes valides. Les canons de 155 ont été retrouvés et détruits dans un chemin creux à l'intérieur des terres. La colonne de secours longe la côte vers l'ouest, puis pousse vers Grandcamp et Maisy.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Rejoindre les Rangers à la Pointe du Hoc | (13 680 ; 24 700) | E9 |
| P | Détruire les 155 mm GPF dissimulés dans le chemin creux | (13 680 ; 24 150) | E9 |
| P | Neutraliser la batterie de Maisy (Les Perruques) | (12 470 ; 24 070) | E9 |
| S | Libérer Grandcamp | (12 830 ; 24 430) | E9 |

**Forces alliées**

- Historique : 2nd et 5th Rangers, 116th Infantry, 743rd Tank Bn.
- En jeu : Joueur + 3 Sherman ; 4 groupes RANGERS ; 4 groupes INF-US.

**Forces ennemies**

- Historique : 914. GR (352. ID) ; artillerie côtière (Heeres-Küsten-Artillerie).

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| 3 × INF + 2 × MG | (13 980 ; 24 500) | E9 | harcèlement du périmètre |
| 4 × ART 155 mm (statiques) | (13 680 ; 24 150) | E9 | statique |
| 1 × PAK + 3 × INF | (12 930 ; 24 330) | E9 | statique |
| 4 × ART 155 + 4 × ART 105 + 2 × MG + 6 × INF | (12 470 ; 23 970) | E8 | défense en tranchées |
| MINE | (12 720 ; 24 070) | E9 | statique |

**Déclencheurs et événements** : Arrivée à la Pointe : les Rangers rejoignent le joueur ; Maisy : la batterie tire sur la route côtière tant qu'elle est active.

**Victoire** : Pointe du Hoc dégagée et Maisy prise. · **Défaite** : Peloton perdu.

*Notes de conception* : Falaises : bordure de carte infranchissable, cratères de bombardement = obstacles.

#### M09 – Norrey, Bretteville et Le Mesnil-Patry

- **Date** : 8 – 11 juin 1944 · **Opération** : Défense de la ligne Oak
- **Char du joueur** : 1st Hussars (6th Canadian Armoured Regiment) – Sherman Firefly
- **Départ** : (23 070 ; 18 530), secteur H7 · **Emprise** : X 22000 – 24170, Y 17000 – 19130
- **Difficulté** : ★★★★☆ · **Durée visée** : 35 min

**Contexte historique.** Les Panther de la 12. SS attaquent Bretteville de nuit, puis Norrey le 9 juin : un Firefly du 1st Hussars en détruit plusieurs en quelques minutes. Le 11 juin, l'attaque mal préparée sur Le Mesnil-Patry coûte au régiment la majorité de ses chars engagés.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Phase 1 (nuit) : défendre Bretteville contre les Panther | (23 280 ; 18 610) | H7 |
| P | Phase 2 : arrêter la compagnie de Panther qui charge Norrey | (23 070 ; 18 130) | H7 |
| S | Phase 3 : attaquer Le Mesnil-Patry et en revenir (survie) | (22 500 ; 18 000) | H7 |
| S | Protéger Putot-en-Bessin | (22 500 ; 18 630) | H7 |

**Forces alliées**

- Historique : Regina Rifles, Royal Winnipeg Rifles, Queen's Own Rifles, 1st Hussars.
- En jeu : Joueur + 2 Firefly + 3 Sherman ; 6 groupes INF-CA ; 3 canons 6-pdr.

**Forces ennemies**

- Historique : 12. SS-Panzer-Division : I./SS-Pz-Regt 12 (Panther), 26. SS-PzGr-Regiment.

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| 4 × PANTHER + 3 × PZG | (23 580 ; 18 260) | H7 | assaut de nuit (phase 1) |
| 6 × PANTHER | (23 670 ; 17 830) | H6 | charge en ligne (phase 2) |
| 3 × PZ4 + 2 × PAK + 6 × PZG | (22 500 ; 17 900) | H6 | défense en champ de blé (phase 3) |
| 1 × MORT + 1 × NEB | (22 700 ; 17 500) | H6 | statique |

**Déclencheurs et événements** : Fin phase 1 : lever du jour ; Phase 2 : les Panther exposent leur flanc en traversant la voie ferrée.

**Victoire** : Phases 1 et 2 réussies. · **Défaite** : Bretteville ou Norrey perdus.

*Notes de conception* : Mécanique de fusées éclairantes en phase de nuit.

#### M10 – Bréville – le verrou de la tête de pont aéroportée

- **Date** : 10 – 12 juin 1944 · **Opération** : Défense de la tête de pont de l'Orne
- **Char du joueur** : 13th/18th Royal Hussars – Sherman
- **Départ** : (28 770 ; 19 500), secteur J7 · **Emprise** : X 28270 – 30550, Y 18400 – 21000
- **Difficulté** : ★★★☆☆ · **Durée visée** : 25 min

**Contexte historique.** À l'est de l'Orne, la 6th Airborne tient une crête mince. Bréville, aux mains des Allemands, menace toute la tête de pont. Le 12 juin au soir, le 12th Parachute Battalion et les 12th Devons attaquent avec un escadron de Sherman.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Repousser l'attaque allemande sur Ranville | (29 020 ; 19 000) | J7 |
| P | Prendre Bréville-les-Monts | (29 440 ; 19 500) | J7 |
| S | Réduire la batterie de Merville réoccupée | (30 050 ; 20 500) | K7 |

**Forces alliées**

- Historique : 6th Airborne Division, 1st Special Service Brigade, 51st Highland (5th Black Watch).
- En jeu : Joueur + 3 Sherman ; 6 groupes PARA ; 1 batterie d'artillerie (2 appels).

**Forces ennemies**

- Historique : 346. ID (857., 858. GR), 711. ID, Kampfgruppe von Luck (21. Pz, 125. PzGr-Regiment).

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| 6 × INF + 2 × MG + 2 × HT | (29 270 ; 18 900) | J7 | assaut à H+3 |
| 2 × STUG + 4 × INF + 2 × MG + 1 × MORT | (29 440 ; 19 500) | J7 | défense |
| 1 × PAK + 3 × INF | (30 050 ; 20 400) | K7 | statique |

**Déclencheurs et événements** : Assaut sur Ranville repoussé : l'attaque de Bréville est lancée ; Tir ami de l'artillerie (aléatoire) sur l'entrée de Bréville.

**Victoire** : Bréville prise. · **Défaite** : Ranville perdue.

*Notes de conception* : Haies + bois de Bavent : visibilité réduite à 300 m.

#### M11 – Carentan et Bloody Gulch

- **Date** : 12 – 13 juin 1944 · **Opération** : Jonction Utah – Omaha
- **Char du joueur** : 66th Armored Regiment, 2nd Armored Division (US) – Sherman M4
- **Départ** : (9 730 ; 22 000), secteur D8 · **Emprise** : X 7620 – 10230, Y 20070 – 22500
- **Difficulté** : ★★★★☆ · **Durée visée** : 30 min

**Contexte historique.** La 101st Airborne a pris Carentan le 12 juin. Le 13 au matin, la 17. SS-PzGr-Div. « Götz von Berlichingen » et le Fallschirmjäger-Regiment 6 contre-attaquent au sud-ouest. Les parachutistes reculent ; vers 10 h 30, le Combat Command A de la 2nd Armored arrive.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Traverser Carentan et rejoindre le front sud-ouest | (9 330 ; 21 600) | D8 |
| P | Briser la contre-attaque sur la cote 30 (Bloody Gulch) | (8 820 ; 21 170) | C8 |
| S | Détruire au moins 5 StuG IV | (8 520 ; 20 970) | C7 |

**Forces alliées**

- Historique : 101st Airborne (501st, 502nd, 506th PIR), 2nd Armored Division (CCA).
- En jeu : Joueur + 5 Sherman ; 6 groupes PARA ; 2 HT-US.

**Forces ennemies**

- Historique : 17. SS-PzGr-Division (SS-Panzer-Abteilung 17, StuG IV) et FJR 6 (von der Heydte).

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| 6 × STUG + 6 × PZG | (8 420 ; 20 920) | C7 | assaut sur deux axes |
| 6 × INF (Fallschirmjäger) + 3 × MG | (9 020 ; 20 870) | D7 | statique |
| 2 × PAK + 2 × PSK | (8 670 ; 21 220) | C8 | embuscade dans les haies |
| 1 × ART | (8 120 ; 20 570) | C7 | statique |

**Déclencheurs et événements** : H+5 : les PARA décrochent, le joueur doit tenir la route de Baupte.

**Victoire** : Contre-attaque brisée. · **Défaite** : Carentan reprise.

*Notes de conception* : Bocage dense : tir limité aux trouées ; coopération infanterie indispensable contre les PSK.

#### M12 – Villers-Bocage

- **Date** : 13 juin 1944 · **Opération** : Perch
- **Char du joueur** : 4th County of London Yeomanry (22nd Armoured Bde, 7th Armoured Div.) – Sherman Firefly
- **Départ** : (19 580 ; 14 470), secteur G5 · **Emprise** : X 18680 – 21580, Y 13270 – 14970
- **Difficulté** : ★★★★★ · **Durée visée** : 35 min

**Contexte historique.** La 7th Armoured tente de déborder Caen par l'ouest. L'avant-garde s'arrête sur le point 213 ; Michael Wittmann surgit avec son Tigre et ravage la colonne arrêtée sur la route. L'après-midi, la bataille se poursuit dans les rues, où les 6-pdr de la 1/7th Queen's guettent les Tigres.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Survivre à l'attaque initiale sur la route du point 213 | (20 780 ; 14 430) | G5 |
| P | Tendre une embuscade aux Tigres dans le centre-ville | (20 180 ; 14 170) | G5 |
| P | Se replier sur la « position de l'île » (Amaye-sur-Seulles) | (19 180 ; 14 170) | G5 |
| S | Récupérer l'équipage du QG du régiment | (20 430 ; 14 220) | G5 |

**Forces alliées**

- Historique : 22nd Armoured Brigade, 1/7th Queen's ; pertes britanniques : plusieurs dizaines de blindés et véhicules.
- En jeu : Joueur + 1 Firefly + 3 CROMWELL ; 4 groupes INF-UK ; 2 canons 6-pdr dans la ville.

**Forces ennemies**

- Historique : schwere SS-Panzer-Abteilung 101 (Tigres de Wittmann et de Möbius), Panzer-Lehr (Panzer IV), puis 2. Panzer-Division le 14.

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| 1 × TIGER (Wittmann) | (21 080 ; 14 230) | H5 | raid le long de la colonne |
| 4 × TIGER | (20 580 ; 14 470) | G5 | assaut sur la ville à H+12 |
| 4 × PZ4 | (20 380 ; 13 770) | G5 | appui de l'assaut |
| 6 × PZG + 2 × PSK | (20 180 ; 13 970) | G5 | infiltration |

**Déclencheurs et événements** : H+0 : la colonne est figée (cibles amies immobiles) ; H+12 : entrée des Tigres en ville ; H+25 : ordre de repli.

**Victoire** : Deux Tigres détruits et repli réussi. · **Défaite** : Peloton perdu.

*Notes de conception* : Ville dense : le Firefly doit tirer de flanc/arrière, le blindage frontal du Tigre résiste aux 75 mm.

#### M13 – Lingèvres et Tilly-sur-Seulles

- **Date** : 14 – 19 juin 1944 · **Opération** : Bataille de Tilly
- **Char du joueur** : 4th/7th Royal Dragoon Guards – Sherman Firefly
- **Départ** : (19 580 ; 17 770), secteur G6 · **Emprise** : X 19080 – 21370, Y 16070 – 18270
- **Difficulté** : ★★★★☆ · **Durée visée** : 30 min

**Contexte historique.** La 50th Division se heurte à la Panzer-Lehr dans le bocage autour de Tilly, qui change de mains de nombreuses fois. À Lingèvres, le 14 juin, un Firefly du 4th/7th Dragoon Guards détruit plusieurs Panther venant contre-attaquer le village.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Prendre Lingèvres avec les Durham Light Infantry | (19 980 ; 17 270) | G6 |
| P | Tenir Lingèvres contre la contre-attaque de Panther | (20 130 ; 17 120) | G6 |
| S | Prendre Tilly-sur-Seulles | (20 870 ; 17 370) | G6 |
| S | Nettoyer Hottot-les-Bagues | (20 350 ; 16 570) | G6 |

**Forces alliées**

- Historique : 50th Northumbrian Division (151st Bde, DLI), 8th Armoured Brigade.
- En jeu : Joueur + 3 Sherman ; 6 groupes INF-UK ; 1 appel Typhoon.

**Forces ennemies**

- Historique : Panzer-Lehr-Division (Panzer-Lehr-Regiment 130, 901./902. PzGr-Lehr-Regiment).

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| 2 × MG + 4 × PZG + 1 × PAK | (19 980 ; 17 270) | G6 | statique |
| 5 × PANTHER | (20 480 ; 16 870) | G6 | contre-attaque à H+10 |
| 3 × PZ4 + 6 × PZG + 2 × PSK | (20 870 ; 17 370) | G6 | statique |
| 2 × STUG + 3 × INF | (20 350 ; 16 570) | G6 | statique |

**Déclencheurs et événements** : Lingèvres prise : contre-attaque des Panther par la route de Tilly.

**Victoire** : Lingèvres tenue et Tilly prise. · **Défaite** : Lingèvres perdue.

*Notes de conception* : Le clocher de Lingèvres sert d'observatoire : le contrôler révèle les ennemis à 800 m.

#### M14 – Batteries du Cotentin et route de Valognes

- **Date** : 9 – 20 juin 1944 · **Opération** : Poussée vers le nord
- **Char du joueur** : 746th Tank Battalion (US) – Sherman M4
- **Départ** : (8 360 ; 25 600), secteur C9 · **Emprise** : X 5060 – 9110, Y 25100 – 27280
- **Difficulté** : ★★★☆☆ · **Durée visée** : 35 min

**Contexte historique.** La 4th Infantry Division remonte la côte est du Cotentin. Les batteries d'Azeville et de Crisbecq bloquent la progression ; plus au nord, Montebourg puis Valognes sont les verrous de la N13 vers Cherbourg.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Prendre la batterie d'Azeville (charges de démolition + lance-flammes) | (8 190 ; 25 970) | C9 |
| P | Prendre la batterie de Crisbecq | (8 610 ; 26 260) | C9 |
| P | Libérer Montebourg | (7 090 ; 26 400) | C9 |
| P | Entrer dans Valognes | (5 560 ; 26 680) | B9 |
| S | Nettoyer la ligne côtière de Quinéville | (8 570 ; 26 780) | C9 |

**Forces alliées**

- Historique : 4th Infantry Division (8th, 12th, 22nd Inf.), 746th Tank Bn.
- En jeu : Joueur + 4 Sherman ; 8 groupes INF-US ; 2 équipes lance-flammes ; tir naval (2 appels).

**Forces ennemies**

- Historique : 709. ID, 243. ID, 919. et 922. GR ; batteries de la Kriegsmarine et de l'armée.

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| 4 × CAS 105 mm + 3 × BUNK + 4 × INF | (8 190 ; 25 970) | C9 | statique |
| 2 × CAS 210 mm + 4 × FLAK20 + 3 × BUNK + 6 × INF | (8 610 ; 26 260) | C9 | statique |
| 2 × PAK + 2 × MG + 4 × INF | (8 570 ; 26 780) | C9 | statique |
| 2 × STUG + 6 × INF + 2 × MG | (7 090 ; 26 400) | C9 | statique |
| 2 × PAK + 6 × INF + 1 × SNP | (5 560 ; 26 480) | B9 | combats de ruines |

**Déclencheurs et événements** : Crisbecq tire sur toute unité à moins de 2 km tant qu'elle est active.

**Victoire** : Valognes atteinte. · **Défaite** : Peloton perdu.

*Notes de conception* : Mission longue découpable en 3 sous-étapes (Azeville/Crisbecq, Montebourg, Valognes).

#### M15 – Couper le Cotentin

- **Date** : 14 – 18 juin 1944 · **Opération** : Attaque vers l'ouest
- **Char du joueur** : Sherman M4 en appui de la 9th Infantry Division (US)
- **Départ** : (6 630 ; 24 430), secteur C9 · **Emprise** : X 1240 – 7130, Y 22170 – 24980
- **Difficulté** : ★★☆☆☆ · **Durée visée** : 25 min

**Contexte historique.** La 82nd Airborne franchit la Douve à Saint-Sauveur-le-Vicomte le 16 juin ; la 9th Infantry Division fonce vers la côte ouest et atteint Barneville le 18 juin, isolant les forces allemandes du nord de la presqu'île.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Franchir la Douve à Saint-Sauveur-le-Vicomte | (4 520 ; 24 400) | B9 |
| P | Atteindre la mer à Barneville | (1 740 ; 24 270) | A9 |
| S | Intercepter les colonnes allemandes vers le sud (Portbail) | (2 160 ; 22 670) | A8 |

**Forces alliées**

- Historique : 82nd Airborne, 9th et 90th Infantry Divisions.
- En jeu : Joueur + 3 Sherman ; 6 groupes INF-US ; 2 HT-US.

**Forces ennemies**

- Historique : 77. ID et restes de la 91. Luftlande-Div., en retraite vers le sud.

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| 1 × PAK + 4 × INF + 2 × MG | (4 520 ; 24 480) | B9 | statique |
| 3 × TRUCK + 2 × HT + 4 × INF | (2 360 ; 22 970) | A8 | colonne en retraite vers le sud |
| 2 × MG + 3 × INF | (1 740 ; 24 270) | A9 | statique |

**Déclencheurs et événements** : Pont de Saint-Sauveur sauté si le joueur arrive après H+8.

**Victoire** : Barneville atteinte. · **Défaite** : Peloton perdu.

*Notes de conception* : Mission rapide de poursuite, bonus pour chaque véhicule de la colonne détruit.

#### M16 – La station radar de Douvres

- **Date** : 17 juin 1944 · **Opération** : Assaut du radar
- **Char du joueur** : 22nd Dragoons (79th Armoured Div.) – Sherman Crab (fléau de déminage)
- **Départ** : (25 710 ; 21 730), secteur I8 · **Emprise** : X 25110 – 26410, Y 20330 – 22230
- **Difficulté** : ★★★☆☆ · **Durée visée** : 25 min

**Contexte historique.** Isolée depuis le Jour J derrière les plages, la station radar de la Luftwaffe tient encore. Le 17 juin, le 41 RM Commando l'attaque avec les blindés spéciaux de la 79th Armoured Division : Crabs pour ouvrir les champs de mines, AVRE pour faire sauter les bunkers.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Ouvrir deux couloirs dans les champs de mines au fléau | (25 710 ; 21 230) | I8 |
| P | Escorter les AVRE jusqu'aux bunkers | (25 710 ; 20 930) | I7 |
| S | Détruire les 3 canons Flak 20 mm sans perdre d'AVRE | (25 910 ; 20 830) | I7 |

**Forces alliées**

- Historique : 41 Royal Marine Commando, 79th Armoured Division (22nd Dragoons, 26th Assault Sqn RE).
- En jeu : Joueur (Crab) + 1 Crab ; 4 AVRE ; 4 groupes COMMANDO-UK.

**Forces ennemies**

- Historique : Environ 230 hommes de la Luftwaffe, retranchés dans deux complexes bétonnés.

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| MINE (2 ceintures) + barbelés | (25 710 ; 21 230) | I8 | statique |
| 5 × PAK 50 mm | (25 710 ; 21 050) | I8 | statique |
| 3 × FLAK20 | (25 910 ; 20 830) | I7 | statique |
| 4 × BUNK + 6 × INF | (25 610 ; 20 930) | I7 | statique |

**Déclencheurs et événements** : Fléau actif : vitesse réduite à 2 km/h, canon inutilisable.

**Victoire** : Station prise. · **Défaite** : Moins de 2 AVRE survivants.

*Notes de conception* : Mission de génie : introduit le Crab jouable.

#### M17 – Festung Cherbourg

- **Date** : 21 – 29 juin 1944 · **Opération** : Prise de Cherbourg
- **Char du joueur** : 70th Tank Battalion (US) – Sherman M4A1
- **Départ** : (5 860 ; 27 180), secteur B10 · **Emprise** : X 260 – 6420, Y 26680 – 29710
- **Difficulté** : ★★★★★ · **Durée visée** : 45 min

**Contexte historique.** Trois divisions du VII Corps encerclent la forteresse. Le Fort du Roule tombe le 25 juin ; le général von Schlieben se rend le 26 dans son abri d'Octeville ; l'arsenal capitule le 27 et la Hague est nettoyée le 1er juillet. Les Allemands ont saboté le port, qui ne servira pas avant plusieurs semaines.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Percer la ceinture de bunkers du « Landfront » | (3 010 ; 27 730) | B10 |
| P | Prendre le Fort du Roule | (3 490 ; 28 220) | B10 |
| P | Capturer le PC de von Schlieben à Octeville | (2 530 ; 28 240) | A10 |
| S | Prendre l'aérodrome de Maupertus | (5 470 ; 28 540) | B10 |
| S | Réduire la batterie Hamburg (4 × 240 mm) qui duelle avec la flotte | (5 920 ; 28 940) | B10 |
| S | Nettoyer le réduit de la Hague | (760 ; 29 210) | A10 |

**Forces alliées**

- Historique : 4th, 9th et 79th Infantry Divisions, 70th et 746th Tank Bn ; appui naval de la Task Force 129.
- En jeu : Joueur + 5 Sherman ; 10 groupes INF-US ; 2 équipes du génie ; tir naval (3 appels) ; 2 frappes P-47.

**Forces ennemies**

- Historique : Festung Cherbourg (général von Schlieben) : restes des 709., 243., 77. et 91. divisions, marins et personnel de la Luftwaffe ; plusieurs dizaines de milliers de prisonniers sur l'ensemble du Cotentin.

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| 6 × BUNK + 4 × PAK + 2 × FLAK88 (Landfront) | (3 010 ; 27 730) | B10 | statique |
| 3 × CAS + 4 × MG + 6 × INF (Fort du Roule) | (3 490 ; 28 220) | B10 | statique |
| 2 × FLAK88 + 4 × FLAK20 | (5 470 ; 28 540) | B10 | statique |
| 4 × ART côtière 240 mm | (5 920 ; 28 940) | B10 | tir sur la mer, retournable vers la terre |
| 8 × INF + 3 × MG + 2 × PSK (ville) | (3 010 ; 28 430) | B10 | combats de rue |
| 2 × BUNK + 4 × INF (PC Octeville) | (2 530 ; 28 240) | A10 | statique |
| 2 × PAK + 4 × INF | (760 ; 29 210) | A10 | statique |

**Déclencheurs et événements** : Fort du Roule pris : la ville est exposée ; Reddition de von Schlieben : -50 % de résistance en ville.

**Victoire** : Fort du Roule + Octeville + arsenal. · **Défaite** : Peloton perdu.

*Notes de conception* : Grande ville : nombreux bâtiments destructibles, rues étroites, port ravagé.

#### M18 – Martlet – Fontenay et Rauray

- **Date** : 25 juin 1944 · **Opération** : Martlet
- **Char du joueur** : 24th Lancers (8th Armoured Bde) – Sherman
- **Départ** : (21 660 ; 17 930), secteur H6 · **Emprise** : X 21160 – 22840, Y 15830 – 18430
- **Difficulté** : ★★★☆☆ · **Durée visée** : 25 min

**Contexte historique.** La 49th (West Riding) Division doit tenir le flanc droit de l'opération Epsom en prenant Fontenay-le-Pesnel puis la crête de Rauray, d'où la 12. SS pourrait prendre en enfilade toute l'offensive.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Prendre Fontenay-le-Pesnel dans le brouillard | (21 660 ; 17 330) | H6 |
| P | Prendre la crête de Rauray (bois de Tessel) | (22 140 ; 16 830) | H6 |
| S | Détruire les Panther de la crête | (22 340 ; 16 630) | H6 |

**Forces alliées**

- Historique : 49th Division (146th et 147th Bde), 24th Lancers, Sherwood Rangers.
- En jeu : Joueur + 3 Sherman ; 6 groupes INF-UK ; 2 Achilles.

**Forces ennemies**

- Historique : 12. SS-Panzer-Division (26. SS-PzGr-Regiment, Panther du I./SS-Pz-Regt 12).

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| 6 × PZG + 2 × MG + 1 × PAK | (21 660 ; 17 330) | H6 | statique |
| 3 × PANTHER + 2 × PZ4 | (22 340 ; 16 630) | H6 | défense de crête |
| 2 × MORT | (22 140 ; 16 330) | H6 | statique |

**Déclencheurs et événements** : Brouillard jusqu'à H+10 (visibilité 150 m).

**Victoire** : Rauray prise. · **Défaite** : Peloton perdu.

*Notes de conception* : Prépare M19.

#### M19 – Epsom – l'Odon et la cote 112

- **Date** : 26 – 30 juin 1944 · **Opération** : Epsom
- **Char du joueur** : 23rd Hussars (29th Armoured Bde, 11th Armoured Div.) – Sherman
- **Départ** : (23 540 ; 18 000), secteur H7 · **Emprise** : X 21640 – 25310, Y 14270 – 18500
- **Difficulté** : ★★★★★ · **Durée visée** : 45 min

**Contexte historique.** 60 000 hommes attaquent pour franchir l'Odon et l'Orne à l'ouest de Caen. Les Écossais de la 15th Division percent à Cheux ; les Argylls prennent intact le pont de Tourmauville ; les chars atteignent la cote 112. Le 29 juin, le II. SS-Panzerkorps venu de l'Est frappe le flanc du « couloir écossais ».

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Franchir la ligne de départ et traverser Cheux | (22 960 ; 17 000) | H6 |
| P | Passer l'Odon au pont de Tourmauville | (23 170 ; 15 870) | H6 |
| P | Atteindre le sommet de la cote 112 | (24 310 ; 15 470) | I6 |
| P | Tenir le couloir contre la contre-attaque du II. SS-Pz-Korps (29 juin) | (22 740 ; 15 530) | H6 |
| S | Prendre Baron-sur-Odon | (23 970 ; 15 900) | H6 |

**Forces alliées**

- Historique : VIII Corps : 15th Scottish, 43rd Wessex, 11th Armoured, 4th Armoured Bde, 31st Tank Bde ; environ 4 000 pertes.
- En jeu : Joueur + 5 Sherman + 1 Firefly ; 8 groupes INF-UK ; artillerie (4 appels).

**Forces ennemies**

- Historique : 12. SS-Pz-Div., sSS-Pz-Abt 101 ; puis 9. SS « Hohenstaufen » et 10. SS « Frundsberg ».

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| 6 × PZG + 2 × PAK + 2 × MG | (22 960 ; 16 750) | H6 | statique |
| 2 × PZ4 + 1 × PAK + 4 × PZG | (23 170 ; 15 720) | H6 | statique |
| 2 × TIGER + 3 × PANTHER | (24 610 ; 15 170) | I6 | tir depuis la contre-pente |
| 1 × NEB + 2 × MORT | (24 310 ; 14 770) | I5 | statique |
| 4 × PZ4 + 3 × STUG + 6 × PZG (9. SS) | (22 140 ; 15 330) | H6 | contre-attaque J+3 |
| 4 × PZ4 + 2 × STUG + 4 × PZG (10. SS) | (24 810 ; 14 970) | I5 | contre-attaque J+3 |

**Déclencheurs et événements** : Jour 1 : Cheux ; jour 2 : Odon ; jour 3 : cote 112 ; jour 4 : défense ; Pluie au jour 1 : terrain boueux, vitesse -30 %.

**Victoire** : Pont de Tourmauville tenu à la fin du jour 4. · **Défaite** : Pont perdu.

*Notes de conception* : Sommet de la cote 112 : terrain plat à découvert, bosquet de noyers (« bois des Castors ») = seul abri.

### Phase 3 – Le bocage et Caen (1er – 25 juillet 1944)

#### M20 – La Haye-du-Puits et le Mont Castre

- **Date** : 3 – 11 juillet 1944 · **Opération** : Offensive du VIII Corps US
- **Char du joueur** : 712th Tank Battalion (US) – Sherman M4
- **Départ** : (4 600 ; 21 870), secteur B8 · **Emprise** : X 3800 – 5820, Y 18570 – 22370
- **Difficulté** : ★★★★☆ · **Durée visée** : 35 min

**Contexte historique.** L'offensive vers le sud s'enlise sous la pluie, dans le bocage et les marais. La 90th Division se bat pendant une semaine dans la forêt du Mont Castre, la 79th prend La Haye-du-Puits maison par maison le 8 juillet.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Prendre la cote 122 du Mont Castre | (5 320 ; 20 430) | B7 |
| P | Nettoyer La Haye-du-Puits | (4 300 ; 21 170) | B8 |
| S | Atteindre la rivière Ay devant Lessay | (4 520 ; 19 070) | B7 |

**Forces alliées**

- Historique : VIII Corps : 79th, 90th ID, 82nd Airborne.
- En jeu : Joueur + 3 Sherman ; 8 groupes INF-US ; artillerie (3 appels).

**Forces ennemies**

- Historique : 353. ID, restes de la 91. et 77. ID, éléments de la 2. SS « Das Reich ».

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| 6 × INF + 3 × MG + 2 × MORT | (5 320 ; 20 530) | B7 | défense en forêt |
| 2 × PZ4 + 2 × STUG (2. SS) | (5 020 ; 20 230) | B7 | contre-attaque à H+12 |
| 6 × INF + 2 × PSK + 1 × PAK | (4 300 ; 21 170) | B8 | statique |

**Déclencheurs et événements** : Pluie continue : vitesse -30 %.

**Victoire** : Mont Castre + La Haye. · **Défaite** : Peloton perdu.

*Notes de conception* : Forêt : seuls les chemins sont praticables.

#### M21 – Windsor – Aérodrome de Carpiquet

- **Date** : 4 juillet 1944 · **Opération** : Windsor
- **Char du joueur** : Fort Garry Horse (10th Canadian Armoured Regiment) – Sherman
- **Départ** : (23 850 ; 17 800), secteur H6 · **Emprise** : X 23350 – 25450, Y 16300 – 18300
- **Difficulté** : ★★★★☆ · **Durée visée** : 30 min

**Contexte historique.** La 8th Canadian Brigade attaque l'aérodrome tenu par une poignée de jeunes de la 12. SS bien retranchés dans les hangars bétonnés. Le village et les hangars nord tombent ; les hangars sud et la tour de contrôle resteront allemands jusqu'à Charnwood.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Prendre le village de Carpiquet | (24 700 ; 17 620) | I6 |
| P | Prendre les hangars nord | (24 550 ; 17 450) | I6 |
| S | Prendre les hangars sud et la tour de contrôle | (24 670 ; 17 250) | I6 |

**Forces alliées**

- Historique : 8th Canadian Bde (North Shore, Chaudière, Queen's Own, Royal Winnipeg Rifles), Fort Garry Horse, Churchill Crocodiles.
- En jeu : Joueur + 3 Sherman + 2 CROC ; 8 groupes INF-CA ; barrage d'artillerie initial.

**Forces ennemies**

- Historique : I./SS-PzGr-Regt 26 (12. SS) : environ 150 à 200 hommes ; Panzer IV et Panther en contre-attaque, 88 mm.

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| 4 × PZG + 2 × MG | (24 700 ; 17 620) | I6 | statique |
| 4 × BUNK + 2 × FLAK88 | (24 550 ; 17 450) | I6 | statique |
| 2 × PANTHER + 3 × PZ4 | (24 950 ; 17 200) | I6 | contre-attaque |
| 1 × NEB | (24 850 ; 16 800) | I6 | statique |

**Déclencheurs et événements** : Village pris : tir de mortiers lourds sur le village.

**Victoire** : Village + hangars nord. · **Défaite** : Peloton perdu.

*Notes de conception* : Piste en dur : zone totalement découverte.

#### M22 – Vire-Taute et Le Dézert

- **Date** : 7 – 11 juillet 1944 · **Opération** : Franchissement de la Vire
- **Char du joueur** : 743rd Tank Battalion (US) – Sherman M4
- **Départ** : (11 520 ; 19 600), secteur D7 · **Emprise** : X 9940 – 12020, Y 16500 – 20100
- **Difficulté** : ★★★★☆ · **Durée visée** : 30 min

**Contexte historique.** La 30th Division franchit la Vire et le canal Vire-Taute le 7 juillet. Le 11, la Panzer-Lehr contre-attaque au Dézert ; elle est arrêtée par l'infanterie, les M10 et l'aviation.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Franchir la Vire et sécuriser Saint-Jean-de-Daye | (11 220 ; 19 200) | D7 |
| P | Repousser la contre-attaque de la Panzer-Lehr au Dézert | (10 740 ; 18 330) | D7 |
| S | Prendre le pont de Pont-Hébert | (11 280 ; 17 000) | D6 |

**Forces alliées**

- Historique : 30th, 9th ID, 3rd Armored, 743rd Tank Bn, 899th TD Bn.
- En jeu : Joueur + 3 Sherman + 2 M10 ; 6 groupes INF-US ; 2 frappes P-47.

**Forces ennemies**

- Historique : Panzer-Lehr (Panther), éléments de la 2. SS et de la 17. SS.

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| 4 × INF + 2 × MG | (11 220 ; 18 950) | D7 | statique |
| 5 × PANTHER + 6 × PZG | (10 440 ; 18 030) | D7 | contre-attaque à H+10 |
| 2 × PZ4 + 1 × PAK | (11 280 ; 17 000) | D6 | statique |

**Déclencheurs et événements** : H+10 : contre-attaque ; Frappe P-47 disponible après la première Panther détruite.

**Victoire** : Le Dézert tenu. · **Défaite** : Saint-Jean-de-Daye perdu.

*Notes de conception* : Mission « défense en bocage ».

#### M23 – Charnwood – Caen nord

- **Date** : 8 – 9 juillet 1944 · **Opération** : Charnwood
- **Char du joueur** : Sherbrooke Fusiliers (27th Canadian Armoured Regiment) – Sherman
- **Départ** : (24 730 ; 19 300), secteur I7 · **Emprise** : X 24230 – 27360, Y 17200 – 19800
- **Difficulté** : ★★★★☆ · **Durée visée** : 40 min

**Contexte historique.** Après le bombardement massif du 7 juillet au soir, trois divisions convergent sur Caen. Buron, Authie et l'abbaye d'Ardenne tombent le 8 ; le 9, les Alliés entrent dans le nord de Caen en ruines et atteignent l'Orne. Les ponts sont détruits.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Prendre Buron | (25 180 ; 18 650) | I7 |
| P | Prendre l'abbaye d'Ardenne | (25 460 ; 18 100) | I7 |
| P | Atteindre l'Orne au centre de Caen (château) | (26 510 ; 17 700) | I6 |
| S | Prendre le bois de Lebisey (appui 3rd British Div.) | (26 860 ; 18 630) | I7 |

**Forces alliées**

- Historique : I Corps : 3rd Canadian, 3rd British, 59th Division ; 2nd Canadian et 33rd Armoured Bde.
- En jeu : Joueur + 4 Sherman ; 10 groupes INF-CA ; barrage roulant.

**Forces ennemies**

- Historique : 12. SS-Pz-Div. et 16. Luftwaffen-Feld-Division.

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| 6 × PZG + 2 × PAK + 2 × PZ4 | (25 180 ; 18 650) | I7 | statique |
| 4 × PZG + 1 × PANTHER + 2 × MG | (25 460 ; 18 100) | I7 | statique |
| 4 × INF + 2 × MG + 1 × PAK | (26 860 ; 18 630) | I7 | statique |
| 6 × INF + 2 × PSK + 1 × SNP | (26 510 ; 17 900) | I6 | combats de ruines |
| 1 × FLAK88 | (26 210 ; 18 000) | I7 | statique |

**Déclencheurs et événements** : Décombres : de nombreuses rues bloquées, passages ouverts au bulldozer.

**Victoire** : Orne atteinte. · **Défaite** : Peloton perdu.

*Notes de conception* : Caen : rubble map, ponts de l'Orne détruits (rive sud = M26).

#### M24 – Jupiter – Cote 112 et Maltot

- **Date** : 10 – 11 juillet 1944 · **Opération** : Jupiter (et Greenline, 15 juillet)
- **Char du joueur** : Royal Scots Greys (4th Armoured Bde) – Sherman
- **Départ** : (24 170 ; 16 500), secteur I6 · **Emprise** : X 22930 – 25980, Y 14070 – 17000
- **Difficulté** : ★★★★★ · **Durée visée** : 40 min

**Contexte historique.** La 43rd (Wessex) Division attaque la cote 112 avec les Churchill de la 31st Tank Brigade et les Sherman de la 4th Armoured Brigade. Éterville est prise, Maltot change plusieurs fois de mains ; le sommet devient un no man's land tenu par les Tigres de la sSS-Pz-Abt 102.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Prendre Éterville | (25 110 ; 16 330) | I6 |
| P | Prendre et tenir Maltot | (25 480 ; 15 830) | I6 |
| P | Tenir le versant nord de la cote 112 | (24 310 ; 15 620) | I6 |
| S | Bonus Greenline : la cote 113 et Évrecy | (23 430 ; 14 830) | H5 |

**Forces alliées**

- Historique : 43rd Wessex Division, 46th Highland Bde, 31st Tank Bde (Churchill), 4th Armoured Bde (Sherman), Crocodiles.
- En jeu : Joueur + 3 Sherman + 3 CHURCHILL ; 8 groupes INF-UK ; artillerie (5 appels).

**Forces ennemies**

- Historique : 10. SS « Frundsberg », 9. SS « Hohenstaufen », schwere SS-Panzer-Abteilung 102 (Tigres).

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| 4 × PZG + 2 × MG | (25 110 ; 16 330) | I6 | statique |
| 2 × TIGER + 6 × PZG + 1 × PAK | (25 480 ; 15 730) | I6 | piège de village |
| 3 × TIGER + 2 × PZ4 | (24 510 ; 15 020) | I6 | tir de contre-pente |
| 2 × NEB + 2 × MORT | (24 310 ; 14 570) | I5 | statique |
| 2 × STUG + 4 × PZG | (23 430 ; 14 830) | H5 | statique |

**Déclencheurs et événements** : Maltot prise : contre-attaque des Tigres.

**Victoire** : Éterville + versant nord de 112 tenus. · **Défaite** : Peloton perdu.

*Notes de conception* : Le sommet ne peut pas être tenu : il est vu par les deux camps (mécanique : présence au sommet = tir de toutes les batteries).

#### M25 – Cote 192 et Saint-Lô

- **Date** : 11 – 19 juillet 1944 · **Opération** : Bataille de Saint-Lô
- **Char du joueur** : 741st Tank Battalion (cote 192) puis 747th Tank Battalion (Saint-Lô) (US) – Sherman
- **Départ** : (14 050 ; 16 800), secteur E6 · **Emprise** : X 11300 – 14550, Y 14070 – 17300
- **Difficulté** : ★★★★☆ · **Durée visée** : 40 min

**Contexte historique.** La cote 192 domine Saint-Lô : la 2nd Infantry Division la prend le 11 juillet. La 29th Division progresse ensuite le long de la crête de Martinville et entre dans Saint-Lô le 18 juillet. Le corps du major Howie, tué la veille, est déposé sur les ruines de l'église Sainte-Croix.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Prendre la cote 192 | (13 750 ; 16 100) | E6 |
| P | Suivre la crête de Martinville | (12 830 ; 15 400) | E6 |
| P | Entrer dans Saint-Lô (Task Force C) | (12 000 ; 15 370) | E6 |
| S | Tenir la place contre l'artillerie allemande | (12 000 ; 15 170) | E6 |

**Forces alliées**

- Historique : 2nd, 29th et 35th Infantry Divisions, 741st et 747th Tank Bn ; pertes très lourdes dans le bocage.
- En jeu : Joueur + 3 Sherman (dont 1 dozer) ; 8 groupes INF-US ; artillerie (4 appels).

**Forces ennemies**

- Historique : 3. Fallschirmjäger-Division (FJR 9), restes de la 352. ID, II. Fallschirm-Korps.

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| 6 × INF (FJ) + 4 × MG + 2 × MORT | (13 750 ; 16 100) | E6 | statique |
| 2 × STUG + 4 × INF + 2 × PSK | (12 830 ; 15 400) | E6 | statique |
| 6 × INF + 2 × PAK + 1 × SNP | (12 000 ; 15 370) | E6 | ruines |
| 2 × NEB + 1 × ART | (11 800 ; 14 570) | D5 | statique |

**Déclencheurs et événements** : Cote 192 prise : la visibilité sur Saint-Lô révèle les positions ennemies.

**Victoire** : Saint-Lô prise. · **Défaite** : Peloton perdu.

*Notes de conception* : Bocage : utiliser le dozer pour percer les haies (mécanique « Rhino »).

#### M26 – Goodwood – la chevauchée des blindés

- **Date** : 18 – 20 juillet 1944 · **Opération** : Goodwood
- **Char du joueur** : 2nd Fife and Forfar Yeomanry (29th Armoured Bde, 11th Armoured Div.) – Sherman
- **Départ** : (29 070 ; 18 800), secteur J7 · **Emprise** : X 26230 – 29940, Y 14370 – 19300
- **Difficulté** : ★★★★★ · **Durée visée** : 45 min

**Contexte historique.** Trois divisions blindées débouchent de la tête de pont de l'Orne après un bombardement de plus de 2 000 avions. Le défilé dans les champs de mines crée un embouteillage ; à Cagny, des 88 mm réquisitionnés et les canons automoteurs de Becker frappent le flanc ; sur la crête de Bourguébus, la 1. SS et la 21. Pz arrêtent la charge. Les pertes britanniques sont estimées entre 250 et 400 chars mis hors de combat.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Franchir les champs de mines britanniques et la voie ferrée | (28 210 ; 17 130) | J6 |
| P | Dépasser Le Mesnil-Frémentel | (28 210 ; 16 730) | J6 |
| P | Neutraliser les 88 de Cagny (sinon contourner) | (28 880 ; 16 530) | J6 |
| P | Atteindre Hubert-Folie / Bras | (27 370 ; 16 030) | J6 |
| S | Atteindre la crête de Bourguébus | (28 170 ; 15 570) | J6 |
| S | Prendre Caen-Vaucelles (opération Atlantic, flanc droit) | (26 730 ; 17 100) | I6 |

**Forces alliées**

- Historique : VIII Corps : 11th Armoured, Guards Armoured, 7th Armoured Divisions.
- En jeu : Joueur + 6 Sherman + 2 Firefly ; 4 groupes INF-UK (8th Rifle Brigade) ; 2 frappes Typhoon.

**Forces ennemies**

- Historique : 16. Luftwaffen-Feld-Div. (désorganisée par le bombardement), 21. Pz (KG von Luck, Sturmgeschütz-Abt. 200 de Becker), sPzAbt 503 (Tigre I et II), 1. SS « LSSAH », 12. SS.

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| 4 × FLAK88 | (28 880 ; 16 530) | J6 | tir sur le flanc nord |
| 6 × BECKER | (28 610 ; 16 430) | J6 | tir sur le flanc est |
| 3 × TIGER + 2 × TIGER2 | (29 440 ; 17 170) | J6 | contre-attaque à H+10 |
| 4 × PZG + 2 × MG | (28 210 ; 16 730) | J6 | statique |
| 6 × PANTHER + 4 × PZ4 (1. SS) | (28 170 ; 15 270) | J6 | défense de crête |
| 4 × PAK + 2 × JPZ4 | (27 570 ; 15 880) | J6 | statique |
| 2 × NEB | (28 470 ; 14 870) | J5 | statique |

**Déclencheurs et événements** : H+0 : bombardement (ennemis de la zone de bombardement à 30 % de PV) ; H+10 : les Tigres d'Émiéville s'activent ; H+25 : orage, l'offensive s'arrête.

**Victoire** : Hubert-Folie atteint avec au moins un véhicule survivant. · **Défaite** : Peloton perdu.

*Notes de conception* : La plus grande bataille de chars britannique : plaine ouverte, champs de blé, voies ferrées en remblai.

#### M27 – Atlantic et Spring – la crête de Verrières

- **Date** : 18 – 25 juillet 1944 · **Opération** : Atlantic / Spring
- **Char du joueur** : 2nd Canadian Armoured Brigade – Sherman
- **Départ** : (26 050 ; 16 270), secteur I6 · **Emprise** : X 25550 – 28200, Y 14030 – 16770
- **Difficulté** : ★★★★★ · **Durée visée** : 35 min

**Contexte historique.** Sur la rive ouest de l'Orne, la 2nd Canadian Division attaque vers la crête de Verrières. Le 25 juillet, le Black Watch du Canada est presque anéanti devant Fontenay-le-Marmion ; le Royal Hamilton Light Infantry prend et tient Verrières. Les Allemands s'infiltrent par les puits de mine de Saint-Martin.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Prendre Saint-Martin-de-Fontenay et fermer les puits de mine | (26 250 ; 15 770) | I6 |
| P | Prendre et tenir le village de Verrières | (26 940 ; 15 430) | I6 |
| S | Prendre May-sur-Orne | (26 300 ; 14 830) | I5 |
| S | Prendre Tilly-la-Campagne | (27 700 ; 15 170) | J6 |

**Forces alliées**

- Historique : 2nd Canadian Infantry Division (4th, 5th, 6th Bde), 2nd Canadian Armoured Bde.
- En jeu : Joueur + 4 Sherman ; 8 groupes INF-CA ; artillerie (4 appels).

**Forces ennemies**

- Historique : 1. SS « LSSAH », 9. SS, 272. ID ; Tigres de la sSS-Pz-Abt 101.

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| 4 × PZG + 2 × MG (sortent des puits) | (26 350 ; 15 690) | I6 | réapparition tant que les puits sont ouverts |
| 4 × PANTHER + 2 × TIGER | (26 940 ; 15 030) | I6 | contre-attaque |
| 4 × PZG + 2 × PAK | (26 300 ; 14 830) | I5 | statique |
| 4 × PZG + 2 × PZ4 + 2 × MG | (27 700 ; 15 170) | J6 | statique |
| 2 × NEB | (27 240 ; 14 530) | J5 | statique |

**Déclencheurs et événements** : Puits fermés (génie escorté) : fin des réapparitions.

**Victoire** : Verrières tenue. · **Défaite** : Peloton perdu.

*Notes de conception* : Crête en pente douce : avantage au défenseur, visibilité totale.

### Phase 4 – La percée (25 juillet – 7 août 1944)

#### M28 – Cobra – la percée

- **Date** : 25 – 27 juillet 1944 · **Opération** : Cobra
- **Char du joueur** : 66th Armored Regiment, CCA 2nd Armored Division (US) – Sherman équipé « Rhino »
- **Départ** : (10 740 ; 16 530), secteur D6 · **Emprise** : X 8920 – 11750, Y 11730 – 17030
- **Difficulté** : ★★★★☆ · **Durée visée** : 40 min

**Contexte historique.** Après un bombardement de saturation sur la route Saint-Lô–Périers (qui tue aussi des soldats américains, dont le général McNair), la Panzer-Lehr est disloquée. Le CCA de la 2nd Armored exploite par Saint-Gilles et Canisy.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Franchir la zone bombardée (cratères) | (10 740 ; 15 630) | D6 |
| P | Prendre Saint-Gilles | (10 630 ; 15 000) | D6 |
| P | Atteindre Canisy | (10 570 ; 14 070) | D5 |
| S | Prendre le carrefour du Mesnil-Herman | (11 250 ; 12 230) | D5 |
| S | Appuyer la prise de Marigny | (9 420 ; 14 770) | D5 |

**Forces alliées**

- Historique : VII Corps : 1st, 4th, 9th, 30th ID, 2nd et 3rd Armored Divisions ; environ 1 500 bombardiers lourds.
- En jeu : Joueur + 6 Sherman ; 6 groupes INF-US (sur HT) ; 3 frappes P-47.

**Forces ennemies**

- Historique : Panzer-Lehr (quelques dizaines de chars survivants), 5. Fallschirmjäger-Div., Kampfgruppe Heinz (275. ID).

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| 2 × PANTHER (épaves partiellement opérationnelles) + 4 × INF | (10 740 ; 15 430) | D6 | statique |
| 3 × PZ4 + 2 × PAK + 4 × PZG | (10 630 ; 15 000) | D6 | statique |
| 2 × STUG + 4 × INF | (10 570 ; 14 070) | D5 | statique |
| 1 × FLAK88 + 2 × INF | (11 250 ; 12 230) | D5 | statique |
| 4 × INF + 2 × MG + 1 × PAK | (9 420 ; 14 770) | D5 | statique |

**Déclencheurs et événements** : H+0 : zone bombardée = sol de cratères, vitesse -50 % ; Saint-Gilles pris : exploitation, ennemis en déroute.

**Victoire** : Canisy atteinte. · **Défaite** : Peloton perdu.

*Notes de conception* : Mission « rupture » : peu d'ennemis mais terrain très lent.

#### M29 – La poche de Roncey et la nuit de Saint-Denis-le-Gast

- **Date** : 28 – 30 juillet 1944 · **Opération** : Exploitation de Cobra
- **Char du joueur** : 2nd Armored Division (US) – Sherman M4
- **Départ** : (9 570 ; 11 110), secteur D4 · **Emprise** : X 7050 – 10070, Y 9660 – 11810
- **Difficulté** : ★★★★☆ · **Durée visée** : 30 min

**Contexte historique.** Des colonnes allemandes encerclées tentent de fuir vers le sud. Les P-47 détruisent une colonne bloquée à Roncey ; dans la nuit du 28 au 29, la 2. SS et la 17. SS percent un barrage de la 2nd Armored à Saint-Denis-le-Gast.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Bloquer la route à Notre-Dame-de-Cenilly | (9 270 ; 11 110) | D4 |
| P | Repousser la percée de nuit à Saint-Denis-le-Gast | (7 850 ; 10 160) | C4 |
| S | Achever la colonne de Roncey avec l'appui aérien | (8 180 ; 11 220) | C4 |

**Forces alliées**

- Historique : 2nd Armored Division (CCB), 4th Infantry Division.
- En jeu : Joueur + 4 Sherman ; 4 groupes INF-US ; 3 frappes P-47 (de jour).

**Forces ennemies**

- Historique : 2. SS « Das Reich », 17. SS, restes de la 6. FJR et de la 91. ID.

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| 6 × TRUCK + 4 × HT + 2 × PZ4 | (8 180 ; 11 220) | C4 | colonne bloquée |
| 4 × PZ4 + 2 × STUG + 6 × PZG | (7 550 ; 10 560) | C4 | percée de nuit |
| 4 × PZG + 2 × PSK | (8 870 ; 11 310) | C4 | infiltration |

**Déclencheurs et événements** : Nuit : pas d'appui aérien, fusées éclairantes.

**Victoire** : Barrage tenu jusqu'à l'aube. · **Défaite** : Barrage percé par plus de 4 blindés.

*Notes de conception* : Combat de nuit à courte portée.

#### M30 – Avranches et le pont de Pontaubault

- **Date** : 30 – 31 juillet 1944 · **Opération** : Ruée vers la Bretagne
- **Char du joueur** : 4th Armored Division (US), Combat Command B – Sherman M4A1
- **Départ** : (5 980 ; 12 670), secteur B5 · **Emprise** : X 3090 – 8280, Y 3230 – 13570
- **Difficulté** : ★★★☆☆ · **Durée visée** : 30 min

**Contexte historique.** La 4th Armored traverse Coutances et dévale la côte. Elle prend Avranches le 30 juillet et le pont de Pontaubault intact le 31 : la porte de la Bretagne est ouverte. Patton y fera passer sept divisions en trois jours.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Traverser Coutances | (5 980 ; 13 070) | B5 |
| P | Prendre Avranches | (7 480 ; 4 730) | C2 |
| P | Capturer intact le pont de Pontaubault | (7 530 ; 3 830) | C2 |
| S | Repousser la contre-attaque sur Avranches | (7 780 ; 5 030) | C2 |
| S | Reconnaître Granville | (3 590 ; 8 070) | B3 |

**Forces alliées**

- Historique : VIII Corps : 4th et 6th Armored Divisions.
- En jeu : Joueur + 6 Sherman ; 4 groupes INF-US (HT).

**Forces ennemies**

- Historique : Unités en déroute du LXXXIV. Armeekorps ; éléments de la 5. FJ-Div.

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| 2 × PAK + 3 × INF | (5 980 ; 12 920) | B5 | statique |
| 2 × STUG + 6 × INF | (7 680 ; 5 030) | C2 | contre-attaque à H+12 |
| 1 × FLAK88 + 4 × INF + charges de démolition | (7 530 ; 3 730) | C2 | fait sauter le pont à H+20 |
| 2 × INF + 1 × MG | (3 590 ; 8 070) | B3 | statique |

**Déclencheurs et événements** : H+20 : le pont saute si non capturé.

**Victoire** : Pont de Pontaubault intact. · **Défaite** : Pont détruit.

*Notes de conception* : Course contre la montre.

#### M31 – Bluecoat – le pont de la Souleuvre

- **Date** : 30 juillet – 2 août 1944 · **Opération** : Bluecoat
- **Char du joueur** : 23rd Hussars (11th Armoured Div.) – Sherman
- **Départ** : (16 970 ; 14 100), secteur F5 · **Emprise** : X 15520 – 18630, Y 8920 – 14600
- **Difficulté** : ★★★★☆ · **Durée visée** : 35 min

**Contexte historique.** Les Britanniques attaquent au sud de Caumont dans un bocage très dense. Une patrouille de Household Cavalry découvre intact le pont de la Souleuvre (« Dickie's Bridge ») à la jonction des deux armées allemandes ; la 11th Armoured s'y engouffre et libère Le Bény-Bocage, puis bute sur Estry.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Prendre Saint-Martin-des-Besaces | (16 020 ; 11 830) | F4 |
| P | Tenir le pont de la Souleuvre | (16 100 ; 10 550) | F4 |
| P | Libérer Le Bény-Bocage | (16 290 ; 10 070) | F4 |
| S | Attaquer Estry (9. SS) | (18 130 ; 9 420) | G4 |

**Forces alliées**

- Historique : VIII et XXX Corps : 11th Armoured, Guards Armoured, 15th Scottish, 43rd Wessex, 6th Guards Tank Bde.
- En jeu : Joueur + 4 Sherman ; 1 AC (Household Cavalry) ; 6 groupes INF-UK.

**Forces ennemies**

- Historique : 326. ID, 21. Pz, 9. et 10. SS, schwere Panzerjäger-Abteilung 654 (Jagdpanther).

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| 4 × INF + 2 × MG + 1 × PAK | (16 020 ; 11 830) | F4 | statique |
| 2 × JPANTHER | (16 600 ; 10 750) | F4 | embuscade |
| 2 × PZ4 + 4 × INF | (16 290 ; 10 070) | F4 | statique |
| 4 × PANTHER + 6 × PZG + 2 × PSK | (18 130 ; 9 420) | G4 | statique |

**Déclencheurs et événements** : Pont tenu : l'aile allemande est coupée.

**Victoire** : Le Bény-Bocage libéré. · **Défaite** : Pont perdu.

*Notes de conception* : Bocage profond, routes creuses.

#### M32 – Mont Pinçon

- **Date** : 5 – 6 août 1944 · **Opération** : Bluecoat (XXX Corps)
- **Char du joueur** : 13th/18th Royal Hussars – Sherman
- **Départ** : (20 900 ; 11 830), secteur G4 · **Emprise** : X 20050 – 21750, Y 9910 – 12330
- **Difficulté** : ★★★★☆ · **Durée visée** : 25 min

**Contexte historique.** Le point culminant de la région (365 m) est attaqué en vain plusieurs jours par la 43rd Wessex. Le 6 août au soir, quelques Sherman trouvent un chemin et grimpent jusqu'au sommet dans le brouillard ; l'infanterie les rejoint à l'aube.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Trouver le chemin du sommet (reconnaissance) | (20 550 ; 11 110) | G4 |
| P | Atteindre le sommet du Mont Pinçon | (20 850 ; 10 810) | G4 |
| P | Tenir le sommet jusqu'à l'aube | (20 850 ; 10 710) | G4 |

**Forces alliées**

- Historique : 43rd Wessex Division, 13th/18th Hussars.
- En jeu : Joueur + 2 Sherman ; 4 groupes INF-UK (arrivent à l'aube).

**Forces ennemies**

- Historique : 276. ID et éléments de la 10. SS.

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| 2 × PAK + 3 × MG | (20 550 ; 10 810) | G4 | verrouillent les accès |
| 4 × INF + 1 × MORT | (20 850 ; 10 810) | G4 | statique |
| 2 × STUG + 4 × PZG | (21 250 ; 10 410) | H4 | contre-attaque à l'aube |

**Déclencheurs et événements** : Brouillard au sommet : visibilité 100 m.

**Victoire** : Sommet tenu. · **Défaite** : Peloton perdu.

*Notes de conception* : Le jeu étant sans relief, le Mont Pinçon est un plateau surélevé décoratif : bonus d'observation au sommet.

#### M33 – Vire

- **Date** : 2 – 7 août 1944 · **Opération** : Avance du V Corps US
- **Char du joueur** : 747th Tank Battalion (US) – Sherman M4
- **Départ** : (13 780 ; 12 330), secteur E5 · **Emprise** : X 13280 – 15850, Y 7490 – 12830
- **Difficulté** : ★★★☆☆ · **Durée visée** : 25 min

**Contexte historique.** Après Saint-Lô, la 29th Division pousse vers Vire, nœud routier rasé par les bombardements du 6 juin. La ville tombe le 7 août.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Prendre les hauteurs nord de Vire | (15 350 ; 8 390) | F3 |
| P | Entrer dans Vire et franchir la Vire | (15 350 ; 7 990) | F3 |

**Forces alliées**

- Historique : 29th Infantry Division, 747th Tank Bn.
- En jeu : Joueur + 3 Sherman ; 6 groupes INF-US.

**Forces ennemies**

- Historique : 3. FJ-Div., II. SS-Pz-Korps (éléments).

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| 4 × INF (FJ) + 2 × MG + 1 × PAK | (15 350 ; 8 390) | F3 | statique |
| 6 × INF + 2 × PSK + 2 × STUG | (15 350 ; 7 990) | F3 | ruines |

**Déclencheurs et événements** : Pont de Vire détruit : franchissement par le gué.

**Victoire** : Vire prise. · **Défaite** : Peloton perdu.

*Notes de conception* : Ville en ruines.

### Phase 5 – Mortain et la poche de Falaise (7 – 21 août 1944)

#### M34 – Lüttich – Mortain et la cote 314

- **Date** : 7 – 12 août 1944 · **Opération** : Contre-attaque allemande « Lüttich »
- **Char du joueur** : 743rd Tank Battalion (US) – Sherman M4
- **Départ** : (12 400 ; 4 570), secteur E2 · **Emprise** : X 11900 – 15650, Y 3430 – 5670
- **Difficulté** : ★★★★★ · **Durée visée** : 40 min

**Contexte historique.** Hitler ordonne de couper le couloir d'Avranches. Dans la nuit du 7 août, plusieurs Panzer-Divisions attaquent par Mortain. Le 2e bataillon du 120th Infantry, isolé sur la cote 314, dirige l'artillerie américaine pendant six jours ; les Typhoon brisent les colonnes au Mesnil-Tôve.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Arrêter la 2. Pz au Mesnil-Tôve | (13 670 ; 4 870) | E2 |
| P | Tenir Saint-Barthélemy contre la 1. SS | (14 170 ; 4 550) | E2 |
| P | Rompre l'encerclement de la cote 314 | (14 900 ; 3 930) | E2 |
| S | Reprendre Mortain | (14 400 ; 4 080) | E2 |
| S | Ravitailler la cote 314 (obus fumigènes chargés de plasma) | (14 900 ; 4 080) | E2 |

**Forces alliées**

- Historique : 30th Infantry Division (2/120th Inf. sur la cote 314 : environ 700 hommes), 3rd Armored, 4th ID ; Typhoon de la RAF.
- En jeu : Joueur + 4 Sherman + 2 M10 ; 6 groupes INF-US ; 4 frappes Typhoon (à partir de H+10, brouillard levé).

**Forces ennemies**

- Historique : 2. Pz, 2. SS, 116. Pz, éléments de la 1. SS et de la 17. SS : environ 150 à 200 blindés selon les sources, beaucoup moins réellement engagés.

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| 6 × PANTHER + 4 × PZ4 + 6 × PZG (2. Pz) | (13 970 ; 5 170) | E2 | assaut vers l'ouest |
| 4 × PANTHER + 6 × PZG (1. SS) | (14 470 ; 4 750) | E2 | assaut dans le brouillard |
| 4 × PZ4 + 2 × STUG + 8 × PZG (2. SS) | (15 150 ; 3 930) | F2 | siège de la cote |
| 4 × PZG + 2 × PAK | (14 400 ; 4 080) | E2 | statique |
| 2 × NEB | (14 900 ; 4 380) | E2 | statique |

**Déclencheurs et événements** : H+0 à H+10 : brouillard, pas d'appui aérien ; H+10 : Typhoon disponibles.

**Victoire** : Cote 314 dégagée. · **Défaite** : Cote 314 tombe.

*Notes de conception* : Mission défensive puis offensive.

#### M35 – Totalize – l'attaque de nuit et la fin de Wittmann

- **Date** : 7 – 8 août 1944 · **Opération** : Totalize (phase 1)
- **Char du joueur** : 1st Northamptonshire Yeomanry (33rd Armoured Bde) – Sherman Firefly
- **Départ** : (27 370 ; 16 330), secteur J6 · **Emprise** : X 26640 – 28840, Y 12500 – 16830
- **Difficulté** : ★★★★★ · **Durée visée** : 35 min

**Contexte historique.** Attaque de nuit inédite : colonnes blindées guidées par des projecteurs, des balles traçantes et des radiobalises, infanterie en Kangaroo. Au matin, Saint-Aignan-de-Cramesnil est pris. Vers midi, les Tigres de Wittmann contre-attaquent à découvert devant Gaumesnil ; les Firefly embusqués dans le bois les prennent de flanc.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Suivre la colonne de nuit jusqu'à Saint-Aignan | (28 340 ; 14 270) | J5 |
| P | S'embusquer dans le bois et détruire les Tigres qui remontent la N158 | (27 730 ; 13 880) | J5 |
| S | Prendre Cintheaux | (28 110 ; 13 520) | J5 |
| S | Neutraliser la Flak 88 de Bretteville-sur-Laize | (27 140 ; 13 000) | J5 |

**Forces alliées**

- Historique : II Canadian Corps : 2nd Canadian ID, 51st Highland, 33rd et 2nd Canadian Armoured Bde ; 1 000 bombardiers en appui.
- En jeu : Joueur + 3 Firefly + 3 Sherman ; 4 KANGAROO avec INF-UK ; bombardement initial.

**Forces ennemies**

- Historique : 89. ID, 12. SS (Kampfgruppe Waldmüller, Tigres de la sSS-Pz-Abt 101).

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| 6 × INF + 2 × PAK + 2 × MG | (28 340 ; 14 120) | J5 | statique |
| 5 × TIGER + 2 × PZ4 | (27 730 ; 13 380) | J5 | assaut vers le nord à H+20 |
| 4 × PZG + 1 × PAK | (28 110 ; 13 520) | J5 | statique |
| 2 × FLAK88 | (27 140 ; 13 000) | J5 | statique |

**Déclencheurs et événements** : Nuit : suivre les traçantes (navigation) ; H+20 : contre-attaque des Tigres.

**Victoire** : Tigres repoussés. · **Défaite** : Saint-Aignan perdu.

*Notes de conception* : Mission emblématique pour le Firefly : tir de flanc à 800 m.

#### M36 – Worthington Force et la cote 195

- **Date** : 9 – 10 août 1944 · **Opération** : Totalize (phase 2)
- **Char du joueur** : British Columbia Regiment (28th Canadian Armoured Regiment) – Sherman
- **Départ** : (28 310 ; 13 720), secteur J5 · **Emprise** : X 27630 – 30300, Y 11930 – 14220
- **Difficulté** : ★★★★★ · **Durée visée** : 30 min

**Contexte historique.** De nuit, la Worthington Force doit prendre la cote 195. Elle se trompe de direction et s'installe sur une hauteur près d'Estrées-la-Campagne, où la 12. SS l'encercle et la détruit dans la journée. La nuit suivante, les Argylls du Canada prennent la cote 195 par infiltration silencieuse.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Survivre sur la cote 140/111 jusqu'à l'arrivée des Polonais | (29 400 ; 12 830) | J5 |
| P | Détruire au moins 4 blindés ennemis | (29 700 ; 12 530) | J5 |
| S | Bonus nuit : prendre la cote 195 avec les Argylls | (28 130 ; 12 670) | J5 |
| S | Reconnaître le bois de Quesnay | (28 770 ; 12 500) | J5 |

**Forces alliées**

- Historique : Worthington Force (BCR + Algonquin Regiment) : environ 47 chars perdus ; 1st Polish Armoured Division sur le flanc.
- En jeu : Joueur + 5 Sherman ; 3 groupes INF-CA ; aucune artillerie (hors portée radio).

**Forces ennemies**

- Historique : 12. SS (Tigres, Panther, Jagdpanzer IV), 89. ID.

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| 3 × TIGER + 3 × PANTHER | (29 800 ; 12 430) | J5 | encerclement |
| 3 × JPZ4 | (28 770 ; 12 500) | J5 | statique |
| 4 × PZG + 2 × MORT | (29 100 ; 13 030) | J5 | statique |
| 4 × INF + 2 × MG | (28 130 ; 12 670) | J5 | statique |

**Déclencheurs et événements** : H+15 : les Polonais tentent une percée de secours.

**Victoire** : Survie jusqu'à H+20. · **Défaite** : Peloton perdu.

*Notes de conception* : Mission « dernier carré » : munitions limitées.

#### M37 – La 2e DB : Alençon, Écouves, Écouché

- **Date** : 11 – 13 août 1944 · **Opération** : Avance du XV Corps US
- **Char du joueur** : 501e Régiment de chars de combat, 2e Division blindée – Sherman M4A2
- **Départ** : (33 890 ; 180), secteur L1 · **Emprise** : X 30170 – 34390, Y 0 – 6170
- **Difficulté** : ★★★★☆ · **Durée visée** : 40 min

**Contexte historique.** La 2e DB du général Leclerc, au sein du XV Corps de Patton, libère Alençon le 12 août, contourne la forêt d'Écouves, prend Carrouges et Écouché. Le 13, Bradley arrête l'avance vers le nord devant Argentan : la poche reste ouverte.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Libérer Alençon et saisir le pont de la Sarthe | (33 890 ; 530) | L1 |
| P | Nettoyer la forêt d'Écouves | (32 000 ; 2 500) | K1 |
| P | Prendre Écouché et le pont de l'Orne | (31 010 ; 5 370) | K2 |
| S | Prendre le château de Carrouges | (30 670 ; 2 780) | K1 |
| S | Reconnaître Argentan (sans l'attaquer) | (32 200 ; 5 650) | K2 |

**Forces alliées**

- Historique : 2e DB (environ 16 000 hommes et 160 Sherman), 5th Armored Division US, 79th et 90th ID.
- En jeu : Joueur + 5 Sherman ; 6 groupes INF-FR (RMT) ; 2 M10 (RBFM) ; 2 frappes P-47.

**Forces ennemies**

- Historique : 9. Panzer-Division, 116. Pz, éléments de la Panzer-Lehr et de la 708. ID.

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| 2 × PAK + 4 × INF | (33 890 ; 730) | L1 | statique |
| 3 × PANTHER + 6 × PZG + 2 × PSK | (32 000 ; 2 500) | K1 | embuscades forestières |
| 2 × PZ4 + 4 × INF | (30 670 ; 2 780) | K1 | statique |
| 4 × PANTHER + 3 × PZ4 + 6 × PZG (116. Pz) | (31 310 ; 5 670) | K2 | contre-attaque |
| 2 × FLAK88 | (32 300 ; 5 650) | K2 | statique |

**Déclencheurs et événements** : H+25 : ordre d'arrêt (Bradley) : ne pas franchir la ligne Argentan.

**Victoire** : Écouché tenue. · **Défaite** : Peloton perdu.

*Notes de conception* : Seule campagne française jouable : immatriculations et noms de chars de la 2e DB.

#### M38 – Tractable et Falaise

- **Date** : 14 – 17 août 1944 · **Opération** : Tractable
- **Char du joueur** : Governor General's Foot Guards (4th Canadian Armoured Div.) – Sherman
- **Départ** : (28 130 ; 12 970), secteur J5 · **Emprise** : X 27630 – 32100, Y 8710 – 13470
- **Difficulté** : ★★★★☆ · **Durée visée** : 40 min

**Contexte historique.** Attaque de jour sous un écran de fumée : les blindés canadiens chargent à travers la vallée de la Laison. La cote 159 tombe le 16 ; Falaise est prise le 17 par la 2nd Canadian Division après le combat de l'école Saint-Jean.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Traverser l'écran de fumée et franchir la Laison | (30 530 ; 11 670) | K4 |
| P | Prendre Potigny | (29 100 ; 10 960) | J4 |
| P | Prendre la cote 159 | (30 090 ; 9 730) | K4 |
| P | Libérer Falaise (école Saint-Jean) | (30 090 ; 9 210) | K4 |
| S | Saisir les gués de la Dives à Jort (Polonais) | (31 600 ; 10 890) | K4 |

**Forces alliées**

- Historique : II Canadian Corps : 3rd Canadian ID, 4th Canadian Armoured, 1st Polish Armoured, 2nd Canadian ID.
- En jeu : Joueur + 5 Sherman ; 6 groupes INF-CA (Kangaroo) ; écran fumigène ; 2 appels d'artillerie.

**Forces ennemies**

- Historique : 85. ID, 89. ID, restes de la 12. SS.

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| 2 × PAK + 4 × INF | (30 530 ; 11 520) | K4 | statique |
| 2 × PZ4 + 4 × INF | (29 100 ; 10 960) | J4 | statique |
| 2 × FLAK88 + 1 × TIGER + 4 × PZG | (30 090 ; 9 730) | K4 | statique |
| 6 × PZG + 2 × MG + 1 × SNP (école) | (30 090 ; 9 210) | K4 | statique |
| 2 × INF + 1 × MG | (31 600 ; 10 890) | K4 | statique |

**Déclencheurs et événements** : Fumée H+0 à H+8 : visibilité 80 m ; Laison franchissable seulement aux gués ou par fascines.

**Victoire** : Falaise prise. · **Défaite** : Peloton perdu.

*Notes de conception* : Le bombardement allié peut tomber court (aléatoire) : à éviter en restant hors des zones marquées en jaune.

#### M39 – Saint-Lambert-sur-Dive

- **Date** : 18 – 21 août 1944 · **Opération** : Fermeture de la poche
- **Char du joueur** : South Alberta Regiment (29th Canadian Armoured Reconnaissance Regiment) – Sherman
- **Départ** : (33 260 ; 8 260), secteur L3 · **Emprise** : X 31970 – 34190, Y 6780 – 8760
- **Difficulté** : ★★★★★ · **Durée visée** : 40 min

**Contexte historique.** Le major David Currie tient Saint-Lambert avec une poignée de chars et quelques compagnies d'infanterie face au flot des unités allemandes qui fuient la poche. Il recevra la Victoria Cross ; des milliers de prisonniers sont faits.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Prendre Saint-Lambert-sur-Dive | (33 270 ; 7 690) | L3 |
| P | Tenir le village pendant 3 vagues de sortie | (33 270 ; 7 540) | L3 |
| P | Interdire le gué de Moissy | (33 690 ; 7 380) | L3 |
| S | Faire au moins 50 prisonniers | (33 420 ; 7 790) | L3 |

**Forces alliées**

- Historique : South Alberta Regiment, Argyll and Sutherland Highlanders of Canada, Lincoln and Welland.
- En jeu : Joueur + 4 Sherman ; 4 groupes INF-CA ; artillerie (6 appels).

**Forces ennemies**

- Historique : Débris de la 7. Armee et de la 5. Panzerarmee : colonnes mélangées de toutes armes, véhicules hippomobiles.

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| Vague 1 : 6 × TRUCK + 4 × HT + 8 × INF | (32 870 ; 7 490) | K3 | sortie vers l'est |
| Vague 2 : 3 × PANTHER + 2 × PZ4 + 6 × PZG | (32 770 ; 7 690) | K3 | sortie en force |
| Vague 3 : 2 × TIGER + 4 × HT + 10 × INF | (33 290 ; 7 280) | L3 | percée désespérée |
| 2 × NEB | (32 470 ; 7 390) | K3 | statique |

**Déclencheurs et événements** : Chaque vague : 4 min ; fin de vague = reddition partielle (prisonniers).

**Victoire** : 3 vagues contenues. · **Défaite** : Village perdu.

*Notes de conception* : Afficher une jauge de « débordement » plutôt qu'une défaite immédiate.

#### M40 – Chambois et le Mont-Ormel (« Maczuga »)

- **Date** : 18 – 21 août 1944 · **Opération** : Fermeture de la poche
- **Char du joueur** : 2e Régiment blindé, 1re Division blindée polonaise – Sherman
- **Départ** : (34 900 ; 8 500), secteur L3 · **Emprise** : X 32990 – 35810, Y 6760 – 10020
- **Difficulté** : ★★★★★ · **Durée visée** : 45 min

**Contexte historique.** Les Polonais du général Maczek s'emparent de la cote 262 (la « massue ») et font leur jonction avec la 90th Division US à Chambois le 19 août. Encerclés, attaqués de l'intérieur par les unités en fuite et de l'extérieur par la 2. SS, ils tiennent jusqu'à l'arrivée des Canadian Grenadier Guards le 21.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Occuper la cote 262 (Mont-Ormel) | (34 600 ; 8 100) | L3 |
| P | Faire la jonction avec les Américains à Chambois | (34 200 ; 7 260) | L3 |
| P | Tenir le Mont-Ormel 3 jours (attaques intérieures et extérieures) | (34 600 ; 7 980) | L3 |
| S | Battre le « couloir de la mort » à l'artillerie | (33 690 ; 7 380) | L3 |

**Forces alliées**

- Historique : 1re DB polonaise (environ 1 500 hommes et 80 chars sur la cote 262), 90th ID US, 4th Canadian Armoured.
- En jeu : Joueur + 5 Sherman + 1 Firefly ; 6 groupes INF-PL ; artillerie canadienne (3 appels à partir de J+2) ; munitions limitées.

**Forces ennemies**

- Historique : 2. SS « Das Reich » et 9. SS (de l'extérieur, depuis Vimoutiers), 116. Pz, 12. SS et unités en fuite (de l'intérieur).

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| 4 × PANTHER + 4 × PZ4 + 8 × PZG (2. SS) | (35 310 ; 9 520) | L4 | attaque extérieure J+2 |
| 3 × PZ4 + 2 × STUG + 8 × PZG (fuyards) | (34 000 ; 7 900) | L3 | attaque intérieure J+1 |
| 2 × TIGER + 6 × PZG | (33 900 ; 7 460) | L3 | percée vers l'est |
| 6 × TRUCK + 4 × HT | (33 490 ; 7 380) | L3 | colonnes |

**Déclencheurs et événements** : J+1 : coupure totale du ravitaillement ; J+3 : arrivée des Canadian Grenadier Guards.

**Victoire** : Cote 262 tenue jusqu'à J+3. · **Défaite** : Cote 262 perdue.

*Notes de conception* : Bataille finale de la poche ; épilogue avec mémorial de Montormel.

### Phase 6 – Vers la Seine (17 – 30 août 1944)

#### M41 – Mantes – premier franchissement de la Seine

- **Date** : 19 – 20 août 1944 · **Opération** : Avance du XV Corps US
- **Char du joueur** : 749th Tank Battalion (US) – Sherman M4
- **Départ** : (41 180 ; 11 100), secteur N4 · **Emprise** : X 40680 – 42000, Y 10600 – 12100
- **Difficulté** : ★★☆☆☆ · **Durée visée** : 20 min

**Contexte historique.** La 79th Infantry Division atteint Mantes le 19 août et franchit la Seine dans la nuit sur des barques et une passerelle ; à la nuit du 20, chars et canons sont sur la rive est. La Luftwaffe tente en vain de détruire les ponts.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Sécuriser Mantes | (41 680 ; 11 300) | N4 |
| P | Couvrir la construction du pont (attaques aériennes) | (41 830 ; 11 450) | N4 |
| S | Passer sur la rive est | (41 980 ; 11 600) | N4 |

**Forces alliées**

- Historique : 79th Infantry Division, 749th Tank Bn, 5th Armored Division.
- En jeu : Joueur + 3 Sherman ; 4 groupes INF-US ; 2 batteries antiaériennes.

**Forces ennemies**

- Historique : Arrière-gardes dispersées ; raids de la Luftwaffe.

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| 1 × PZ4 + 4 × INF | (41 780 ; 11 500) | N4 | statique |
| 4 × raids aériens (Fw 190) | (41 830 ; 11 450) | N4 | attaques à H+5, H+10, H+15 |

**Déclencheurs et événements** : Pont terminé à H+15.

**Victoire** : Pont intact à H+15. · **Défaite** : Pont détruit.

*Notes de conception* : Mission courte, variation antiaérienne (mitrailleuse de tourelle).

#### M42 – Poursuite : Lisieux et la Touques

- **Date** : 17 – 24 août 1944 · **Opération** : Paddle / I Corps
- **Char du joueur** : 5th Royal Inniskilling Dragoon Guards (7th Armoured Div.) – Sherman Firefly
- **Départ** : (32 010 ; 14 270), secteur K5 · **Emprise** : X 31210 – 36380, Y 13770 – 25970
- **Difficulté** : ★★★☆☆ · **Durée visée** : 30 min

**Contexte historique.** Le I Corps britannique pousse vers l'est. La 7th Armoured et la 51st Highland atteignent Lisieux, défendue à l'est par la 12. SS, et la libèrent le 22-23 août ; sur la côte, la 6th Airborne et la brigade belge Piron libèrent Deauville, Pont-l'Évêque et Honfleur.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Franchir la Dives à Mézidon | (31 710 ; 14 270) | K5 |
| P | Libérer Lisieux sans endommager la basilique | (35 680 ; 16 370) | L6 |
| S | Prendre Pont-l'Évêque | (35 120 ; 21 000) | L8 |
| S | Rejoindre la brigade Piron à Honfleur | (35 770 ; 25 470) | L9 |

**Forces alliées**

- Historique : 7th Armoured, 51st Highland, 49th Division, 6th Airborne, brigade belge Piron, brigade néerlandaise Princesse Irène.
- En jeu : Joueur + 2 Firefly + 2 CROMWELL ; 6 groupes INF-UK.

**Forces ennemies**

- Historique : 272. ID, 346. ID, 711. ID, arrière-gardes de la 12. SS.

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| 2 × PAK + 4 × INF | (31 710 ; 14 270) | K5 | statique |
| 2 × PZ4 + 6 × PZG + 2 × PSK | (35 880 ; 16 370) | L6 | défense de la rive est |
| 1 × STUG + 4 × INF | (35 120 ; 21 000) | L8 | statique |
| 2 × INF + 1 × MG | (35 770 ; 25 470) | L9 | statique |

**Déclencheurs et événements** : Pénalité de score si la basilique est touchée.

**Victoire** : Lisieux libérée. · **Défaite** : Peloton perdu.

*Notes de conception* : Mission « ville historique ».

#### M43 – Vernon – franchissement de la Seine

- **Date** : 25 – 28 août 1944 · **Opération** : Assaut de la Seine (XXX Corps)
- **Char du joueur** : 4th/7th Royal Dragoon Guards (8th Armoured Bde) – Sherman
- **Départ** : (40 280 ; 14 300), secteur N5 · **Emprise** : X 39780 – 41680, Y 13800 – 15500
- **Difficulté** : ★★★☆☆ · **Durée visée** : 30 min

**Contexte historique.** La 129th Brigade de la 43rd Wessex traverse la Seine en barques sous le feu le 25 août au soir. Les sapeurs construisent un pont léger puis un pont Bailey de classe 40 en environ 25 heures ; les blindés passent pour élargir la tête de pont.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Appuyer l'assaut en barques par le tir direct depuis la rive ouest | (40 630 ; 14 500) | N5 |
| P | Détruire les nids de mitrailleuses dans les falaises nord | (41 030 ; 14 800) | N5 |
| P | Passer le pont Bailey et élargir la tête de pont | (40 980 ; 14 900) | N5 |

**Forces alliées**

- Historique : 43rd Wessex Division, 8th Armoured Brigade, génie du XXX Corps.
- En jeu : Joueur + 3 Sherman ; 6 groupes INF-UK ; écran fumigène.

**Forces ennemies**

- Historique : 49. ID et arrière-gardes ; peu de blindés.

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| 4 × MG + 2 × MORT + 6 × INF (falaises) | (41 030 ; 14 800) | N5 | statique |
| 1 × PAK + 1 × STUG | (41 180 ; 15 000) | N6 | contre-attaque |

**Déclencheurs et événements** : Pont Bailey terminé à H+15.

**Victoire** : Tête de pont élargie. · **Défaite** : Pont détruit.

*Notes de conception* : Mission de franchissement de fleuve.

#### M44 – Elbeuf, la forêt de la Londe et Rouen

- **Date** : 24 – 30 août 1944 · **Opération** : Poursuite vers la Seine (1re Armée canadienne)
- **Char du joueur** : 2nd Armored Division (US) à Elbeuf, puis 2nd Canadian Armoured Bde – Sherman
- **Départ** : (38 430 ; 20 770), secteur M7 · **Emprise** : X 37930 – 39790, Y 20270 – 26300
- **Difficulté** : ★★★★☆ · **Durée visée** : 40 min

**Contexte historique.** La 2nd Armored US remonte la Seine jusqu'à Elbeuf, puis passe le relais aux Canadiens. Dans la forêt de la Londe, des arrière-gardes allemandes protègent les derniers bacs : les combats sont coûteux. Rouen est libérée le 30 août.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Prendre Elbeuf | (38 930 ; 21 070) | M8 |
| P | Nettoyer la forêt de la Londe | (39 020 ; 22 000) | N8 |
| P | Entrer dans Rouen | (39 290 ; 25 800) | N9 |
| S | Détruire les bacs allemands sur la Seine | (39 270 ; 22 200) | N8 |

**Forces alliées**

- Historique : 2nd Armored Division US, 2nd et 3rd Canadian ID, 4th Canadian Armoured Division.
- En jeu : Joueur + 4 Sherman ; 6 groupes INF-CA ; 2 appels d'artillerie.

**Forces ennemies**

- Historique : Arrière-gardes des 331. et 344. ID, éléments de la 2. SS et 12. SS.

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| 2 × PAK + 4 × INF | (38 930 ; 21 070) | M8 | statique |
| 6 × INF + 4 × MG + 2 × MORT + 2 × STUG | (39 020 ; 22 000) | N8 | défense forestière |
| 6 × TRUCK (bacs) | (39 270 ; 22 200) | N8 | statique |
| 4 × INF + 1 × PAK | (39 290 ; 25 800) | N9 | statique |

**Déclencheurs et événements** : Forêt : visibilité 150 m.

**Victoire** : Rouen atteinte. · **Défaite** : Peloton perdu.

*Notes de conception* : Clôture de la bataille de Normandie.

### Bonus (septembre 1944)

#### M45 – Bonus – Forteresse du Havre

- **Date** : 10 – 12 septembre 1944 · **Opération** : Astonia
- **Char du joueur** : 30th Armoured Brigade (79th Armoured Div.) – Sherman Crab
- **Départ** : (35 010 ; 26 980), secteur L9 · **Emprise** : X 33610 – 35510, Y 25980 – 27480
- **Difficulté** : ★★★★★ · **Durée visée** : 45 min

**Contexte historique.** Hors du cadre strict de la bataille de Normandie : le port fortifié du Havre est attaqué par la 49th et la 51st Division avec tous les blindés spéciaux de la 79th Armoured. La garnison du colonel Wildermuth (environ 11 000 hommes) se rend le 12 septembre.

**Objectifs**

| | Objectif | Position (X ; Y) | Secteur |
|---|---|---|---|
| P | Ouvrir des brèches dans les champs de mines et le fossé antichar | (34 660 ; 26 780) | L9 |
| P | Escorter AVRE et Crocodiles jusqu'aux forts | (34 360 ; 26 630) | L9 |
| P | Atteindre le port | (34 110 ; 26 480) | L9 |

**Forces alliées**

- Historique : I Corps : 49th et 51st Divisions, 79th Armoured Division (Crab, AVRE, Kangaroo, Crocodile).
- En jeu : Joueur (Crab) + 2 Crab ; 4 AVRE ; 2 CROC ; 8 groupes INF-UK.

**Forces ennemies**

- Historique : Garnison de la forteresse : environ 11 000 hommes, batteries côtières et fossé antichar.

| Composition en jeu | Position (X ; Y) | Secteur | Comportement |
|---|---|---|---|
| MINE (3 ceintures) + fossé antichar | (34 660 ; 26 780) | L9 | statique |
| 6 × BUNK + 4 × PAK + 2 × FLAK88 | (34 360 ; 26 630) | L9 | statique |
| 8 × INF + 4 × MG | (34 110 ; 26 480) | L9 | statique |

**Déclencheurs et événements** : Fossé franchissable seulement par fascine d'AVRE.

**Victoire** : Port atteint. · **Défaite** : Moins de 2 AVRE.

*Notes de conception* : Mission débloquée après M44.

## 10. Logistique, dépôts et points de réparation

Un dépôt recharge munitions et carburant en 30 s et répare en 60 s (chenille, moteur, tourelle). Il n'est actif que si la ligne de front de la date le place en zone alliée.

| Phase | Dépôts actifs (ID) | Remarques |
|---|---|---|
| Phase 1 – Jour J | `UTAH`, `STLAURENT`, `ARROMANCHES`, `COURSEULLES`, `SWORD` | Plages : LST et LCT ; Mulberry en construction |
| Phase 2 – La tête de pont | `STMDM`, `STLAURENT`, `ARROMANCHES`, `BAYEUX`, `COURSEULLES`, `OUISTREHAM`, `CARENTAN` | La tempête du 19 – 22 juin détruit le Mulberry A (Saint-Laurent) : dépôt désactivé après le 19 juin |
| Phase 3 – Le bocage et Caen | `ARROMANCHES`, `BAYEUX`, `ISIGNY`, `CARENTAN`, `CHERBOURG`, `COURSEULLES` | Port de Cherbourg en remise en état |
| Phase 4 – La percée | `STLO`, `COUTANCES`, `BAYEUX`, `CAEN` | Dépôts avancés derrière Cobra |
| Phase 5 – Mortain et la poche de Falaise | `AVRANCHES`, `VIRE`, `CAEN`, `ALENCON`, `STLO` | Allonge des lignes : distances de ravitaillement croissantes |
| Phase 6 – Vers la Seine | `FALAISE`, `ARGENTAN`, `LISIEUX`, `ALENCON`, `EVREUX` | Red Ball Express à partir du 25 août (camions, voies à sens unique) |

## 11. Intégration technique

### 11.1 Conversion des coordonnées

Pour placer un objet à partir de coordonnées réelles, appliquer l'interpolation linéaire par morceaux de la section 2.2 :

```
X = interp(longitude, [-1.98, -1.65, -1.15, -0.85, -0.20, 0.25, 1.80], [0, 2500, 11000, 16000, 30000, 36000, 42000])
Y = interp(latitude,  [48.40, 48.70, 49.00, 49.42, 49.76],              [0, 5000, 11500, 25500, 30000])
```

Les lieux de l'index ont en plus subi la passe de séparation : utiliser leurs coordonnées publiées, pas la formule.

### 11.2 Format du fichier `normandie_carte_donnees.json`

```json
{ "carte":   { "largeur_m": 42000, "hauteur_m": 30000, "origine": "coin sud-ouest", "secteur_m": 3000 },
  "lieux":   [ { "id": "CAEN", "nom": "Caen", "type": "GV", "x": 0, "y": 0, "lat": 0, "lon": 0, "info": "…" } ],
  "fleuves": { "Orne": [[x, y], …] },
  "routes":  { "RN13": ["CHERBOURG", "VALOGNES", …] },
  "zones":   [ { "nom": "…", "type": "bocage|plaine|marais|foret|relief", "polygone": [[x, y], …] } ],
  "fronts":  [ { "date": "12 juin", "ligne": [[x, y], …] } ],
  "missions":[ { "id": "M01", "start_xy": [x, y], "bbox": [x0, y0, x1, y1], "objectifs": […], "ennemis": […] } ] }
```

### 11.3 Liste de contrôle

- [ ] Masque terre/mer importé à partir de la carte (la côte de l'image est la référence).
- [ ] Chaque pont de l'index existe, avec un état (intact, détruit, réparé) par mission.
- [ ] Les marais sont des zones de vitesse, pas des obstacles absolus, sauf indication contraire.
- [ ] Les variantes « ruines » des villes sont associées aux dates.
- [ ] Chaque mission ne charge que son emprise + 1 km (streaming), le reste de la carte reste en basse définition.
- [ ] Les sites mémoriels (abbaye d'Ardenne, Mont-Ormel, cimetières) ne sont jamais des cibles destructibles.

## 12. Sources, limites et précautions

- Les positions réelles sont celles des localités (centre-bourg) ou des sites mémoriels ; elles sont approximatives à quelques centaines de mètres, ce qui est sans effet après compression.
- Les effectifs historiques sont des ordres de grandeur couramment admis ; ils varient selon les sources (pertes du Jour J, nombre de chars engagés à Mortain ou à Goodwood, etc.). Les effectifs « en jeu » sont des choix de conception, pas des reconstitutions.
- Les lignes de front sont simplifiées pour le jeu.
- Environ 20 000 civils normands sont morts pendant la bataille : prévoir un ton respectueux (pas de points pour les destructions de bâtiments civils, pénalité pour les tirs sur les civils).

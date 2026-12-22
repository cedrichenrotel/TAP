# TAP — A shared-world retro text adventure (42 project)

Sujet complet : `en.subject TAP.pdf` (v1.4). Langage choisi : **Go** (module `project/TAP`).

## Le projet en bref
Un MUD multijoueur : un **serveur TCP**, un **client CLI**, un **client GUI** (pas curses), un monde statique en **YAML/JSON**.
- Protocole : RFC 42TAP (document joint au sujet, **pas encore dans le repo**, à ajouter). Commandes : CONNECT, LOOK, MOVE, CHAT, TAKE, DROP, INVENTORY, TALK, ATTACK, STATUS, QUEST, QUESTS, WHO, GROUP, QUIT, plus les events `EVT ...` poussés par le serveur.
- Transport : TCP, UTF-8, un message par ligne (`\n`). Le serveur envoie `OK hello proto=1` à la connexion.
- Monde minimum : 8 salles avec des boucles et une branche optionnelle, 3 rôles de PNJ, 4 items (dont 2 récupérables), 2 quêtes.
- Combat : 100 HP au départ, respawn à 0 HP dans un endroit sûr avec moins de vie, ATTACK/STATUS (+ DEFEND/FLEE au choix).
- Logs structurés (JSON) : connexions/déconnexions avec IP, commandes, réponses/erreurs, changements d'état du monde, quêtes, abus (flood).
- Le serveur retire l'état d'un joueur déconnecté **avant** de diffuser son départ. Les clients restent réactifs pendant qu'ils reçoivent des events.
- Outil de build : cibles install, run-server, run-client, run-client-gui, lint, clean.
- README en anglais avec les sections imposées (voir chapitre VI du sujet).

## Structure prévue
```
cmd/server/main.go   serveur TCP (en cours)
cmd/client/main.go   client CLI
cmd/gui/main.go      client GUI
internal/            logique partagée (monde, commandes, protocole)
```

## Façon de travailler (important)
- Le sujet impose de **comprendre chaque ligne** : il y aura une évaluation par les pairs, avec peut-être une modification du code en direct.
- Claude **explique et guide**, avec des squelettes commentés si besoin. **L'utilisateur écrit le code lui-même.** Pas de gros blocs à copier-coller sans explication.
- Réponses en français.

## Avancement
1. ✅ `go.mod` créé.
2. 🔄 `cmd/server/main.go` : serveur TCP de base.
   - L'utilisateur découvre Go : expliquer chaque nouvelle notion ligne par ligne. Go installé dans `~/.local/go` (sans sudo).
   - ✅ Compris et écrit : `package main`, `import`, `func main()`, `net.Listen` + `err`, `if err != nil` / `log.Fatal`, `defer listener.Close()`, `fmt.Println("port:", listener.Addr())`. Compile.
   - ✅ Boucle `for` + `Accept()`, `go handleClient(conn)`, `defer conn.Close()`, `conn.RemoteAddr()`, noms exportés (majuscule). Testé avec `nc` : « New player: 127.0.0.1 ».
   - ✅ `bufio.Scanner` + `for scanner.Scan()`, goroutines (3 = main + 2 joueurs), `fmt.Fprintln(conn, ...)`, `OK hello proto=1`, if/else (accolades obligatoires, else sur la même ligne). Répond OK à LOOK, `ERR unknown command` au reste.
   - ✅ Parser `strings.Fields`, slices, `words[0]`, panic sur ligne vide compris (lecture de la stack trace) et corrigé avec `len(words) == 0` + `continue`.
   - ✅ Dispatcher `switch words[0]` (LOOK, QUIT → `return` → defer Close, default ERR). Plus tard : une fonction par commande.
   - (ancien) dispatcher (`switch` ou fonctions `handleLook`…), à justifier dans README « Architecture ».
   - README : sections du sujet pré-remplies (TODO), section Server et AI usage écrites. Logins : cehenrot, matgiber.
   - Test : `go run ./cmd/server` puis `nc localhost 4242`.
3. 🔄 Liste des joueurs connectés, partagée et protégée par un `sync.Mutex`, pour pouvoir diffuser à tous (CHAT GLOBAL).
   - Code découpé par thème : `main.go` (Listen/Accept), `client.go` (map `clients`, `mu sync.Mutex`, `removeClient`, bientôt `addClient`/`broadcast`), `handler.go` (`handleClient` + switch des commandes). Ajout dans la map sous verrou : ✅.
   - ✅ `removeClient(conn)` : suppression sous verrou, appelée par `defer` (ordre LIFO : passe avant `conn.Close()`). Testé avec `-race` et 20 clients simultanés : 0 race.
   - ✅ `broadcast(msg)` (verrou + `for player := range clients`). Notions vues : `range`, `:=` vs `=`, portée des variables, shadowing.
   - ✅ `CHAT GLOBAL <msg>` : guard clauses (`len(words) < 3`, `words[1] != "GLOBAL"`, `continue`), `strings.Join(words[2:], " ")`, `EVT GLOBAL CHAT <addr> <msg>`. Testé avec 2 clients et `-race` : OK.
   - RFC ajouté dans `rfc/protocol-rfc.html`. Récap du 15/12 fait (go, defer LIFO, slices `[2:]`, mutex en lecture, `scanner.Err`).
   - ✅ **Format du protocole** (liste de tâches, à cocher) :
     - [x] a. Structure : constantes dans `internal/protocol/protocol.go` (package protocol, noms exportés, import `project/TAP/internal/protocol`). Module renommé `project/TAP`.
     - [x] b. Codes maison : 403 UNKNOWN_COMMAND, 407 INSUFFICIENT_COUNT_WORD, 408 UNKNOWN_CHANNEL. Réponses OK aussi en constantes (2e bloc const), format `ERR <3 chiffres> <MESSAGE>`.
     - [x] c. `CHAT` réussi → `OK` seul.
     - [x] d. Points finaux retirés, `OK bye`, `OK hello proto=1` en constante.
     - [x] e. Remplacer `[ERROR]...` et `ERR unknown command.` par les nouveaux codes.
     - [x] f. Commandes insensibles à la casse (RFC 4.2) : `look` = `LOOK`.
     - [x] g. Tester chaque cas avec `nc`.
     - [x] h. README « Protocol Implementation » : documenter les codes maison (écart au RFC).
     - [x] i. `gofmt` sur `client.go`/`handler.go` (Format On Save ne marche pas encore).
   - 🔄 **CONNECT** (liste de tâches, à cocher). Choix : on n'inscrit le joueur dans `clients` qu'après un CONNECT réussi (état AUTHENTICATED du RFC), donc `broadcast` ne touche que des joueurs identifiés.
     - [x] a. Map `clients` : `map[net.Conn]string` (clé = conn, valeur = nom).
     - [x] b. `addClient(conn, name) bool` : sous verrou, parcourir les valeurs ; nom déjà pris → `false` ; sinon inscrire → `true`. Attention : déverrouiller sur les deux chemins (`defer mu.Unlock()`).
     - [x] c. `handleClient` : retirer `addClient` du début (garder `defer removeClient`, `delete` d'une clé absente ne fait rien).
     - [x] d. Constantes `OkConnected = "OK connected"`, `ErrNameInUse = "ERR 201 NAME_IN_USE"` (et renommer `OkConnect` → `OkHello`).
     - [x] e. `case "CONNECT"` : vérifier `len(words) == 2`, appeler `addClient`, répondre OK/ERR, garder le nom dans une variable locale `name`.
     - [x] f. Garde avant le switch : `name == "" && cmd != "CONNECT" && cmd != "QUIT"` → `ERR 203 NOT_CONNECTED`. 2e CONNECT → `ERR 204 ALREADY_CONNECTED` (`if name != ""` en 1er dans le case). `cmd := strings.ToUpper(words[0])` après le test de ligne vide.
     - [x] g. `CHAT` : `EVT GLOBAL CHAT <name> <msg>` au lieu de l'adresse IP.
     - [x] h. Tests `nc` : 2 joueurs, même nom → `ERR 201` ; CHAT avant CONNECT ; déconnexion puis reprise du nom.
     - [x] i. README (Server, Architecture, Protocol Implementation : codes 202, 203, 204).
     - [x] j. Longueur du nom 3 à 15 (`ERR 202 NAME_INVALID`, encore avec `len` = octets), choix maison à documenter. Piège : `len` compte des octets → `utf8.RuneCountInString`.
   - ✅ Refactor dispatcher : `handleConnect(conn, words, name) string` (renvoie le nom, `return name` sur erreur) et `handleChat(conn, words, name)` dans `handler.go`. Notions : fonction qui renvoie une valeur vs non, `continue` → `return`, `[]string` vs `string`. Format `EVT GLOBAL CHAT <name> <msg>` (sans `:`). Idée en suspens : ranger les `handleX` dans `cmd/server/commands.go`.
   - Sprintf / Fprintln / Println compris (brouillon / lettre au joueur / parler tout seul).
   - 🔄 **Sécurisation handler** (liste de tâches, avant de reprendre l'étape 4) :
     - [x] a. Mots en trop : map globale `notArgcommands` (LOOK, QUIT, WHO, INVENTORY, STATUS, QUESTS) + garde avant le switch → `ERR 409 INVALID_COMMAND` (nouveau code maison, à mettre dans le README). Testé.
     - [x] b. Noms insensibles à la casse : `alice` = `Alice` (choix du binôme) → `strings.EqualFold` dans `addClient`, on garde le nom tel que tapé pour l'affichage. À documenter dans le README.
     - [x] c. `broadcast` : un joueur qui ne lit plus bloque tout le serveur (écriture sous verrou) → délai max d'écriture (`SetWriteDeadline`), notion nouvelle.
     - [x] d. Longueur du nom en caractères (`utf8.RuneCountInString`) au lieu d'octets.
     - [ ] e. Anti-flood (plus tard, avec les logs JSON).
4. 🔄 Chargement et validation du monde **JSON** (choix du binôme, au lieu de YAML : `encoding/json` est dans la bibliothèque standard, et le RFC répond déjà en JSON).
   - `data/world.json` créé par le binôme (exemple minimal du sujet : 3 salles, à agrandir à 8 salles, 3 rôles PNJ, 4 objets, 2 quêtes). Syntaxe corrigée (`{ "world": {...} }`). Conseil : préfixer les ID (`loc.`, `item.`, `npc.`) comme dans le RFC.
   - Décisions client GUI (à confirmer avec le binôme) : client natif en Go (Fyne) plutôt que web (le sujet impose TCP ; un client web demanderait une passerelle WebSocket = écart au RFC). Figma Make = maquette visuelle seulement. Images PNG possibles côté client (dossier `assets/` plus tard). Vérifier que Fyne compile sur les postes de l'école (libs GL/X11, pas de sudo).
   - 🔄 `internal/world/world.go` (package world). Notions vues : struct Go vs C, étiquettes `json:"..."` (collées, sans espace), règle des types (texte → string, nombre → int, true → bool, {} → map ou struct, [] → slice), structs emboîtées, Room ne contient que des ID (références à valider), type au singulier / champ au pluriel, ordre des structs libre.
     - [x] `Room` (Name, Description, Exits map[string]string, Items []string, Spawns []Spawn)
     - [x] `Spawn` (NpcType, Count int)
     - [x] `Item` (Name, Description, Obtainable bool)
     - [x] `NPC` (Name, Description, Dialogue []string, Stat Stat `json:"stats"`)
     - [x] `Stat` : stats de combat (HP de départ par type de PNJ ; les HP actuels seront stockés ailleurs, dans l'état du jeu).
     - [x] `World` (Locations map[string]Room, Items map[string]Item, NPCs map[string]NPC). Notions : struct (clés fixes) vs map (clés libres = ID), étiquette mal recopiée = données vides **sans erreur**.
     - [x] `WorldFile` (World `json:"world"`) : point d'entrée pour `json.Unmarshal`, jeté après chargement. Testé : tout le world.json est lu (3 salles, 1 objet, 2 PNJ, HP, sorties, obtainable).
     - [x] `func Load(path string) (World, error)` : `os.ReadFile` + `json.Unmarshal` + `return file.World, nil`. Testé : vrai fichier = 3 salles ; JSON cassé, mauvais type et fichier absent = erreur. Notions : 2 valeurs de retour, `World{}`, `var` vs `:=` vs `=`, `&file`, affectation ≠ expression en Go (pas de `if err = f()`), une bibliothèque renvoie l'erreur sans log. `internal/main.go` supprimé (pas de `package main` dans internal).
     - [x] Appeler `Load` dans `main.go` au démarrage (avant `net.Listen`, `log.Fatal` si erreur).
     - 🔄 Remplir `data/world.json` (voir « Le monde » ci-dessous). Plan des salles **figé** (ne plus le modifier sans accord). L'utilisateur écrit lui-même les fiches PNJ (gitan, gnome faits ; zombie en cours, copie du gnome à remplacer).
     - [ ] Struct `Quest` + champ `Quests` dans `World` (les 2 quêtes ne sont pas encore dans le JSON).
     - [x] `Validate(w World) error` : sorties, spawns (+ `count >= 1`), objets de salle, objets portés par les PNJ (boucle `w.NPCs` hors boucle des salles). Appelée dans `main.go` avec `log.Fatal`. Notions : `range` sur map (clé, valeur) vs slice (position, valeur), `_, ok := m[k]`, `fmt.Errorf` + `%q`/`%d`, boucles imbriquées. Tests : `internal/world/world_test.go` (12 tests, style handler_test). Reste : retirer `fmt.Println(item)` et les 3 `pending`.
     - [x] `gofmt -w internal/world/world.go`.
   - ⚠️ La branche `CH_18/12_Creation_du_monde_partie_1` a été créée depuis `main` **sans** les corrections du handler (409, casse des noms, accents, `SetWriteDeadline`, `handler_test.go`, workflow CI) qui sont sur `CH_18/12_resolution_probleme_cmd/server/andler.go` (commit `4c08341`). À fusionner (PR vers `main`), fusion testée sans conflit. Sécurisation handler : a, b, c, d faits ; reste e (anti-flood, avec les logs JSON). README à compléter : code 409, noms insensibles à la casse, longueur en caractères.

## Le monde : « La nuit de l'ours à chaussette »

### Règles retenues
- **Description d'une salle = décor fixe** (présent, « tu », annonce les sorties). Ce qui peut changer (PNJ qu'on tue, objet qu'on ramasse) a sa propre fiche dans `npcs` / `items` ; `LOOK` = décor + PNJ vivants + objets présents.
- **ID** sans espaces (`strings.Fields` couperait `TAKE ours en peluche`). `npc_type` des `spawns` = clé exacte dans `npcs`. Le `name` n'est que l'affichage.
- Une description par ligne (pas de retour à la ligne dans une chaîne JSON). Pas de `"none"` : omettre `spawns`/`items` si vide.
- Blocage d'un passage par un ennemi = **règle à coder dans `MOVE`**, pas du texte.

### Plan (nord en haut, est à droite) — 8 salles, boucle forêt → trou noir → campement → forêt
```
 [cabane_bucheron]                    [taniere_ours] 🐻 ours
        │                                    │
        │                             [entree_grotte] 🧙 gnome
        │                                    │
 [trou_noir] ◄─est/ouest─► [foret] 🧟 ◄─est/ouest─► [campement_du_gnome]
        │ sud                  │ sud                     │ sud
        └──────────── chemin direct (ne passe pas par la forêt) ──┘
                               │
                           [start] 🚗 ◄─est/ouest─► [camp_forains] 👑 gitan
```
`start` n'a que 2 sorties : nord (forêt), est (camp_forains).

### Histoire (version choisie par l'utilisateur, 21/12)
But du joueur : **sortir de la forêt**. Le roi des gitans connaît le chemin, mais exige un paiement.
1. `start` (la route, la voiture) : réveil après un accident. La **tronçonneuse** est cachée ici.
2. `camp_forains` (camp des gitans) : le **roi des gitans** accepte d'aider le joueur à une condition : lui rapporter les **chaussettes de l'ours à chaussette**. → **Quête 1** (rapporter un objet, donneur : roi).
3. `foret` : le **zombie** barre la route vers l'ouest et l'est. Il ne peut être tué **qu'avec la tronçonneuse**. Mort du joueur → respawn à `start` avec moins de HP.
4. `cabane_bucheron` (optionnelle, par le trou noir) : **trousse de secours** cachée, rend des HP.
5. `entree_grotte` : **Guimly le gnome** bloque l'entrée de la grotte. Droit de passage : un **ticket gagnant**. → **Quête 2** (rapporter un objet, donneur : gnome).
6. Le joueur trouve le **ticket gagnant** (salle à décider), le donne au gnome, qui le laisse passer.
7. `taniere_ours` : le joueur récupère les **chaussettes**.
8. Retour au camp : il les donne au roi → quête 1 terminée → le roi le guide hors de la forêt (fin).

### Contenu
- **PNJ (3 rôles)** : `zombie` = ennemi ; `gitan` (roi) et `gnome` (Guimly) = donneurs de quête ; `ours` = dialogue (ou ennemi optionnel, à décider). Supprimer `merchant`, `guard`, le gik.
- **Objets (4, tous ramassables)** : `tronconneuse` (start), `trousse_secours` (cabane_bucheron), `ticket_gagnant` (salle à décider), `chaussettes` (taniere_ours). Objets fixes possibles en décor (`voiture`, `cheminee`), non obligatoires. Supprimer `ale`.
- **Règles à coder plus tard** : `ATTACK zombie` exige la tronçonneuse dans l'inventaire ; `MOVE` vers la grotte refusé tant que le gnome n'a pas reçu le ticket ; zombie vivant → `MOVE` ouest/est refusé depuis la forêt ; trousse → rend des HP. À documenter dans le README (« Quest System », « Combat System »).
- **Quêtes dans le JSON** : struct `Quest` à créer (ID, donneur, description, objet demandé, récompense).

### Décisions en suspens
- Salle du **ticket gagnant** (suggestion : `trou_noir` ou `campement_du_gnome`, donc après le zombie ; ou `camp_forains`/`start`, accessible dès le début).
- Le zombie bloque-t-il **ouest + est**, ou seulement l'est (alors bloquer aussi le chemin sud trou_noir ↔ campement) ?
- L'ours : PNJ de dialogue (il dort, on prend les chaussettes) ou ennemi à combattre ?
- ID du roi : `gitan` dans `npcs` mais `"npc_type": "forain"` dans `camp_forains` → harmoniser.
- À appliquer dans le JSON (sans écraser les fiches écrites par l'utilisateur : gitan, gnome) : `maison_gik` → `cabane_bucheron`, objets ci-dessus, retirer `merchant`/`guard`/`ale`, fiches zombie (actuellement copie du gnome) et ours.
- L'histoire utilise un terme qui vise une population réelle (« gitans ») ; Claude a proposé « forains », le binôme garde « gitan » pour l'instant.

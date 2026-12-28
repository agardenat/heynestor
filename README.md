# heynestor

Personnage holographique et fenêtre de discussion pour assistant vocal. La tête, le regard et la bouche réagissent à ce que fait l'assistant : écoute, réflexion, attente, réponse, question, erreur.

heynestor affiche ; l'assistant garde le micro, la voix et le modèle. Il lance `heynestor` et échange avec lui en JSON sur stdin et stdout : [PROTOCOL.md](PROTOCOL.md).

## Installation

Linux et macOS :

```sh
curl -fsSL https://raw.githubusercontent.com/agardenat/heynestor/main/install.sh | sh
```

Windows (PowerShell) :

```powershell
irm https://raw.githubusercontent.com/agardenat/heynestor/main/install.ps1 | iex
```

Le script prend la dernière release, vérifie son empreinte et choisit le paquet : Homebrew sous macOS, `.deb` ou `.rpm` sous Linux (`sudo`), archive sinon. Le relancer met à jour.

Installation manuelle :

```sh
brew install agardenat/heynestor/heynestor
```

```sh
sudo apt install ./heynestor_<version>_amd64.deb
```

```sh
sudo dnf install ./heynestor-<version>-1.x86_64.rpm
```

[Dernière release](https://github.com/agardenat/heynestor/releases/latest) : `.deb`, `.rpm`, archives Linux, macOS et Windows (amd64, arm64), `SHA256SUMS`.

La fenêtre s'ouvre avec Chrome, Chromium, Brave ou Edge ; sinon, un onglet s'ouvre dans le navigateur par défaut.

## Réglages

Un assistant peut proposer ses réglages (micro, haut-parleur, modèle…) dans un menu de la fenêtre : événement `options` de [PROTOCOL.md](PROTOCOL.md).

## Fond transparent

`--fade 8s` ou `HEYNESTOR_FADE=8s` : après 8 secondes de repos, seul le personnage reste visible. La fenêtre redevient solide quand l'assistant travaille, répond ou pose une question, et au survol de la souris. L'état `hearing` ne la réveille pas.

La fenêtre se déplace en tirant sur le personnage. L'épingle la garde au premier plan (macOS et Linux sous X11) ; le clic droit sur le personnage ouvre le menu de fenêtre du bureau (Linux). Place, taille et épingle sont retenues.

Sous Linux (WebKitGTK 4.1 et un bureau composité) et macOS, heynestor ouvre alors sa propre fenêtre ; ailleurs, ou si elle ne peut pas s'ouvrir, le navigateur est utilisé sans transparence.

## Nom d'application

Sous Linux, `HEYNESTOR_CLASS` donne le nom d'application vu par le bureau (`heynestor` par défaut), à reprendre dans `StartupWMClass` d'un fichier `.desktop`.

## Démonstration

```sh
heynestor demo
```

```sh
heynestor demo --theme theme.json
```

## Thème

```json
{
  "title": "Ada",
  "language": "en",
  "colors": {
    "primary": "#ffb35c",
    "accent": "#fff4e0",
    "background": "#0d0805",
    "accessories": ["#ff7a7a", "#ffd37a"]
  },
  "accessories": ["glasses", "short_hair", "bowtie"]
}
```

| Clé | Valeurs |
|---|---|
| `title` | titre de la fenêtre |
| `language` | `fr`, `en` |
| `colors.primary`, `accent`, `background` | `#rrggbb` |
| `colors.accessories` | dégradé de gauche à droite (8 couleurs au plus) pour `bowtie` et les maillages `gradient` |
| `accessories` | `bowler`, `short_hair`, `long_hair`, `moustache`, `beard`, `glasses`, `bowtie` ; `[]` pour aucun |
| `meshes` | accessoires 3D fournis par le thème : [PROTOCOL.md](PROTOCOL.md#maillages) |

## Autre personnage

`--avatar <répertoire>` ou `HEYNESTOR_AVATAR` remplace le personnage. Le répertoire contient `avatar.js`, module qui exporte :

```js
export class Avatar {
  constructor(canvas, theme) {}
  draw(pose, time) {}
}
```

`draw` est appelé à chaque image ; `pose` porte la tête (`yaw`, `pitch`, `roll`), le regard, les paupières, la bouche et les effets ; `ghost` va de 0 à 1 quand le fond devient transparent. Les autres fichiers du répertoire sont servis à la page. Script et données locaux seulement, sans WebAssembly.

## Sécurité

- Page servie sur `127.0.0.1` seulement, port aléatoire, lien d'ouverture à usage unique, puis cookie.
- Requêtes d'un autre hôte ou d'une autre origine refusées, aucune ressource externe chargée.
- Discussion gardée en mémoire seulement.

## Développement

```sh
make vet test build
```

Bibliothèque standard Go et [purego](https://github.com/ebitengine/purego) (appel de GTK et de Cocoa sans compilateur C), WebGL 2 et modules JavaScript embarqués tels quels.

Publication : section du CHANGELOG, puis tag `vX.Y.Z`. Le workflow `release` publie la release GitHub et met à jour le tap Homebrew (`HOMEBREW_TAP_TOKEN`).

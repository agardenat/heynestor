# heynestor

Personnage holographique et fenêtre de discussion pour assistant vocal. La tête, le regard et la bouche réagissent à ce que fait l'assistant : écoute, réflexion, attente, réponse, question, erreur.

heynestor affiche ; l'assistant garde le micro, la voix et le modèle. Il lance `heynestor` et échange avec lui en JSON sur stdin et stdout : [PROTOCOL.md](PROTOCOL.md).

## Installation

```sh
brew install agardenat/heynestor/heynestor
```

Sans Homebrew : archive de la [dernière release](https://github.com/agardenat/heynestor/releases/latest) (Linux et macOS, amd64 et arm64), `heynestor` à placer dans le `PATH`.

La fenêtre s'ouvre avec Chrome, Chromium, Brave ou Edge ; sinon, un onglet s'ouvre dans le navigateur par défaut.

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

## Sécurité

- Page servie sur `127.0.0.1` seulement, port aléatoire, lien d'ouverture à usage unique, puis cookie.
- Requêtes d'un autre hôte ou d'une autre origine refusées, aucune ressource externe chargée.
- Discussion gardée en mémoire seulement.

## Développement

```sh
make vet test build
```

Aucune dépendance : bibliothèque standard Go, WebGL 2 et modules JavaScript embarqués tels quels.

Publication : section du CHANGELOG, puis tag `vX.Y.Z`. Le workflow `release` publie la release GitHub et met à jour le tap Homebrew (`HOMEBREW_TAP_TOKEN`).

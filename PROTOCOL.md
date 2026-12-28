# Protocole 1

Un objet JSON par ligne, en UTF-8, 1 Mio au plus. L'assistant écrit les événements sur l'entrée standard de `heynestor` et lit les commandes sur sa sortie standard. Les erreurs sortent sur stderr.

Un type inconnu est ignoré ; un événement invalide est signalé sur stderr et ignoré. La fin de l'entrée standard ferme la fenêtre.

## Événements (assistant → heynestor)

| Type | Champs | Effet |
|---|---|---|
| `hello` | `protocol` (1), `theme` | premier message, obligatoire ; protocole ou thème refusé : arrêt avec erreur |
| `state` | `value`, `for_ms` | état affiché ; `for_ms` : durée d'un état à délai, montrée par une barre |
| `message` | `role` (`user`, `assistant`, `notice`), `text` | ligne ajoutée à la discussion |
| `activity` | `labels` | sources consultées, affichées pendant `thinking` et `waiting` |
| `speech` | `levels` (0 à 1), `hop_ms`, `in_ms`, `reset` | mouvement de la bouche : un niveau toutes les `hop_ms`, à partir de `in_ms` ; `reset` oublie ce qui restait à jouer |
| `gesture` | `name` (`nod`, `shake`, `greet`) | geste de la tête |
| `mic` | `muted` | état du micro |
| `options` | `options` : liste de `id`, `label`, `value`, `choices` (`value`, `label`) | réglages proposés dans la fenêtre (16 au plus, 64 choix chacun) ; chaque envoi remplace le précédent, une liste vide retire le menu |
| `bye` | | fermeture |

États : `idle`, `hearing`, `thinking`, `waiting`, `speaking`, `asking`, `error`.

## Commandes (heynestor → assistant)

| Type | Champs | Sens |
|---|---|---|
| `ready` | `protocol`, `version` | premier message |
| `ask` | `text` | question tapée ; l'assistant la renvoie en `message` s'il l'accepte |
| `stop` | | arrêter la réponse en cours |
| `mic` | `muted` | couper ou rétablir le micro ; l'assistant confirme par un événement `mic` |
| `options` | | menu des réglages ouvert ; l'assistant peut renvoyer un événement `options` à jour |
| `option` | `id`, `value` | choix fait ; l'assistant confirme par un événement `options` |
| `closed` | | fenêtre fermée par l'utilisateur, `heynestor` s'arrête |

## Exemple

```sh
{
  echo '{"type":"hello","protocol":1,"theme":{"title":"Ada"}}'
  sleep 4
  echo '{"type":"message","role":"assistant","text":"Bonjour."}'
  echo '{"type":"state","value":"speaking"}'
  echo '{"type":"speech","levels":[0.2,0.9,0.4,0.1,0.8,0.9,0.3,0],"hop_ms":80}'
  sleep 5
} | heynestor
```

## Maillages

`theme.meshes` ajoute des accessoires propres à un thème, convertis en points à l'affichage.

| Champ | Valeurs |
|---|---|
| `attach` | `head`, `jaw` ou `body` : partie suivie |
| `vertices` | `[x, y, z]`, de -4 à 4 (4096 au plus) |
| `triangles` | indices de trois sommets, sens antihoraire vu de l'extérieur (8192 au plus) |
| `points` | nombre de points (30 000 au plus) |
| `glow` | luminosité, 0 à 4 (1 par défaut) |
| `gradient` | couleurs de `colors.accessories` |

Repère : x vers la droite de l'écran, y vers le haut, z vers l'utilisateur. Yeux à `y = 0.05`, sommet du crâne à `y = 1.06`, menton à `y = -0.9`, tête large de 1,4.

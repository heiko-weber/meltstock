# meltstock

**Description du projet et feuille de route | état actuel : WEB-3a.2d**

[Deutsch](README-de.md) | [English](README-en.md) | [Français](README-fr.md)

## Vision
Plateforme accessible par navigateur pour tous les consommables pris en charge par OpenPrintTag, avec une interface responsive inspirée du générateur officiel.

## Principes retenus
- La spécification officielle OpenPrintTag est l'unique modèle canonique des matériaux et instances.
- `instance_uuid` identifie une instance physique ; l'UID NFC est distinct.
- Les alias lisibles et le journal des mouvements sont des métadonnées d'exploitation séparées.
- Filaments, résines, granulés, poudres et autres classes de matériaux spécifiées.
- Backends NFC déclarant leurs capacités : ACR1552, autres lecteurs PC/SC, Web NFC pour NDEF et éventuellement passerelle mobile native.
- Aucune nouvelle tentative NFC automatique. Conserver l'application Fyne pendant la migration.

## Services
| Conteneur | Responsabilité |
|---|---|
| `web` | Interface commune, orchestration NFC, codec, récupération |
| `materials` | Catalogue officiel, matériaux locaux, validation des schémas |
| `inventory` | Instances, alias, emplacements, consommation, mouvements |

## Feuille de route
| Phase | Objectif |
|---|---|
| WEB-0 | Documenter l'architecture et les API |
| WEB-1 | Trois services Docker, communication interne, contrôles de santé |
| WEB-2 | Catalogue et API matériaux |
| WEB-3 | Stock d'instances identifiées par UUID |
| WEB-4 | Interface responsive inspirée du générateur |
| WEB-5 | Lecteurs NFC interchangeables et lecture |
| WEB-6 | Écriture NFC sûre, sauvegarde et vérification |
| WEB-7 | Récupération, diagnostics et synchronisation |
| WEB-8 | Authentification, HTTPS, migration et validation |

## État actuel
Le catalogue des matériaux avec recherche et détails, ainsi qu'une interface d'inventaire en trois langues, sont disponibles. Le service d'inventaire dispose d'une persistance SQLite, d'endpoints de lecture et d'une inscription qui vérifie les UUID d'instance et valide les UUID de matériaux et de conditionnements dans le catalogue actif. Les mouvements de stock et les fonctions NFC restent à faire. Les textes de l'interface sont disponibles en allemand, anglais et français ; les noms des matériaux et les données du catalogue restent dans leur langue source officielle. L'application Fyne reste indépendante.

## References / Referenzen / Références
- [OpenPrintTag specification](https://specs.openprinttag.org/#/)
- [OpenPrintTag generator](https://openprinttag.org/generator/)
- [OpenPrintTag machine-readable schemas](https://github.com/OpenPrintTag/openprinttag-specification/tree/main/data)
- [Docker Compose](https://docs.docker.com/compose/)

# meltstock

**Description du projet et feuille de route | état actuel : WEB-5a**

[Deutsch](README-de.md) | [English](README-en.md) | [Français](README-fr.md)

## Vision
Plateforme accessible par navigateur pour tous les consommables pris en charge par OpenPrintTag, avec une interface responsive inspirée du générateur officiel.

## Principes retenus
- La spécification officielle OpenPrintTag est l'unique modèle canonique des matériaux et instances.
- `instance_uuid` identifie une instance physique ; l'UID NFC est distinct.
- Les alias lisibles et le journal des mouvements sont des métadonnées d'exploitation séparées.
- Filaments, résines, granulés, poudres et autres classes de matériaux spécifiées.
- Backends NFC déclarant leurs capacités : ACR1552, autres lecteurs PC/SC, Web NFC pour NDEF et éventuellement passerelle mobile native.
- Aucune nouvelle tentative NFC automatique, afin d'éviter toute opération involontaire sur une étiquette.

## Services
| Conteneur | Responsabilité |
|---|---|
| `web` | Interface commune, orchestration NFC, codec, récupération |
| `materials` | Catalogue officiel, matériaux locaux, validation des schémas |
| `inventory` | Instances, alias, emplacements, consommation, mouvements |

## Docker Compose
Par défaut, l'interface web est publiée sur toutes les interfaces réseau de l'hôte Docker au port `8080`. Les appareils du même réseau peuvent ouvrir `http://<ip-de-l-hote-docker>:8080/`. Copiez `.env.example` vers `.env` avant de lancer Compose ; il sélectionne les overlays du catalogue, de la recherche, des UUID et des détails pour ce déploiement. Le snapshot actif du catalogue et ses index générés doivent être présents. Modifiez l'adresse d'écoute ou le port hôte dans `.env`, puis exécutez `docker compose up -d`. Les services matériaux et inventaire restent internes à Docker.

Un point d'accès HTTPS est également disponible à `https://<MELTSTOCK_HTTPS_NAME>/` avec l'autorité de certification locale de Caddy. Exportez son certificat racine public avec `docker compose cp https:/data/caddy/pki/authorities/local/root.crt ./meltstock-root-ca.crt`, puis installez ce fichier comme certificat d'autorité approuvée sur chaque appareil ; cela supprime les avertissements du navigateur et active Web NFC. Le nom HTTPS et le port hôte sont configurables dans `.env`. Ne partagez jamais la clé privée Caddy `root.key`.

L'application ne dispose pas encore d'authentification. Limitez l'accès aux réseaux de confiance avec le pare-feu de l'hôte et ne redirigez pas ces ports depuis Internet.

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
Le catalogue des matériaux avec recherche et détails, ainsi qu'une interface d'inventaire en trois langues, sont disponibles. Le service d'inventaire dispose d'une persistance SQLite, d'une inscription validée par le catalogue, des mouvements de stock et de la gestion des alias et emplacements. La liste est filtrable et récapitule le stock par emplacement et matériau. L'inventaire peut lire et décoder les enregistrements NDEF OpenPrintTag via Web NFC dans les navigateurs compatibles et les contextes sécurisés. Les instances déjà enregistrées s'ouvrent dans l'inventaire ; les nouveaux tags préremplissent le formulaire d'inscription. La lecture ne modifie pas le tag ; l'écriture et les lecteurs PC/SC dédiés ne sont pas encore disponibles. Les textes de l'interface sont disponibles en allemand, anglais et français ; les noms des matériaux et les données du catalogue restent dans leur langue source officielle.

## References / Referenzen / Références
- [OpenPrintTag specification](https://specs.openprinttag.org/#/)
- [OpenPrintTag generator](https://openprinttag.org/generator/)
- [OpenPrintTag machine-readable schemas](https://github.com/OpenPrintTag/openprinttag-specification/tree/main/data)
- [Docker Compose](https://docs.docker.com/compose/)

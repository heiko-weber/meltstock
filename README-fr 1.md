# OpenPrintTag Web

**Description du projet et feuille de route · Projet d’architecture WEB-0 · 12 décembre 2026**

**🌐 Langue :** [English](README.md) · [Deutsch](README-de.md) · **Français**

## Vision

OpenPrintTag Web est une plateforme accessible depuis un navigateur, sur ordinateur ou tablette, pour gérer les consommables d’impression 3D, les instances physiques de matériaux, les stocks et les étiquettes NFC. L’interface de saisie s’inspire du [générateur officiel OpenPrintTag](https://openprinttag.org/generator/), avec en plus un catalogue, la gestion des stocks et des lecteurs. La plateforme fonctionnera sous Docker Compose sur un hôte Linux.

**Principes retenus**

1. **Le seul modèle canonique des matériaux et des instances est la [spécification officielle OpenPrintTag](https://specs.openprinttag.org/#/).** Aucun schéma de matériau concurrent, identifiant d’énumération inventé ou champ NFC propriétaire.
2. Une instance physique de matériau ou de conditionnement est identifiée par **`instance_uuid`**. `material_uuid`, `package_uuid` et `brand_uuid` ont des significations distinctes ; **l’UID physique NFC n’est pas `instance_uuid`**. Les UUID dérivés doivent respecter les règles officielles.
3. Les **alias** lisibles sont des métadonnées applicatives facultatives liées à `instance_uuid`, pas une seconde identité. Les acteurs, événements d’audit et états de synchronisation restent hors de l’enregistrement OpenPrintTag canonique.
4. Le stock doit couvrir **filaments, résines, granulés, poudres et tout autre consommable représentable par la spécification**. L’interface s’adapte à la classe de matériau.
5. Les lecteurs NFC sont des **backends interchangeables déclarant leurs capacités**. Tous ne permettent pas l’écriture de blocs bruts.
6. **Une interface Web commune, trois services distincts.** L’application Fyne fonctionnelle reste une référence jusqu’à la validation de la parité fonctionnelle.

## Architecture cible

| Service / conteneur | Responsabilité | Données persistantes propres |
|---|---|---|
| `openprinttag-web` | Interface responsive, codec et générateur d’images OpenPrintTag, orchestration NFC, choix du lecteur, écriture, relecture, récupération et diagnostic | Sauvegardes NFC, images cibles, rapports d’opération, configuration |
| `openprinttag-materials` | Synchronisation/cache du catalogue officiel, édition sans perte des matériaux locaux, validation par schéma, API matériaux | Définitions de matériaux, documents YAML locaux, cache/index |
| `openprinttag-inventory` | Instances physiques, alias, emplacements, consommation, mouvements, audit et rapprochement NFC | Références d’instances, métadonnées d’exploitation, journal des mouvements |

Les services communiquent via des API HTTP internes versionnées, sans accès direct à la base d’un autre service. Commencer avec des bases SQLite séparées pour les services détenteurs de données ; réévaluer PostgreSQL si la concurrence augmente. Docker Compose définit les réseaux, volumes et dépendances. Seul le composant Web/NFC accède à PC/SC.

## Règles de données et d’identité

- **Définition de matériau :** champs et UUID OpenPrintTag officiels.
- **Instance physique :** `instance_uuid` est la clé métier principale ; les définitions de produit et de matériau sont liées par leurs UUID spécifiés.
- **UID NFC :** identifiant matériel distinct, utile à la recherche, jamais preuve unique d’identité ou d’autorisation.
- **Alias :** nom lisible facultatif ; ne pas inventer de champ NFC pour le stocker.
- **Emplacement et consommation :** utiliser, le cas échéant, les champs Aux officiels `storage_location` et `consumed_weight`. Historique, horodatage, auteur et conflits sont des métadonnées applicatives séparées.
- **Champs YAML inconnus :** les préserver à l’édition. Charger les champs et énumérations depuis les définitions officielles et traiter correctement les entrées obsolètes.
- **Synchronisation :** ne jamais écraser silencieusement le stock par le contenu NFC, ni l’inverse. Signaler les écarts, tracer les changements et accepter uniquement les résultats d’écriture vérifiés.

## Stratégie des backends NFC

Une interface Go commune encapsule les capacités et opérations. Backends envisagés :

- **ACR1552/PC-SC sur l’hôte Docker :** backend de référence pour les blocs ISO-15693, les états de protection, la relecture et l’initialisation complète.
- **Autres lecteurs PC/SC :** adaptateurs après vérification de la compatibilité des commandes et de la géométrie.
- **Web NFC sur appareils Android compatibles :** lecture/écriture NDEF selon navigateur, étiquette et autorisations. Web NFC **ne fournit pas de commandes génériques de bas niveau pour les blocs ISO-15693** ; il n’équivaut donc pas automatiquement à l’ACR1552.
- **Passerelle mobile native :** possibilité pour les tablettes/téléphones dont le navigateur ne fournit pas les fonctions NFC requises.
- **Backend fichier/test :** import/export `.bin`, simulation et tests automatisés.

Chaque backend annonce `read_ndef`, `write_ndef`, `read_raw`, `write_blocks`, `security_status`, `uid`, `verify` et les familles d’étiquettes prises en charge. L’interface désactive les actions non prises en charge. Le serveur sérialise les opérations sur un lecteur physique ; l’écriture exige confirmation, sauvegarde, contrôle UID/image complète, relecture bloc par bloc et vérification finale. Aucun nouvel essai aveugle après un échec.

## Interface Web

Une interface responsive commune aux ordinateurs et tablettes tactiles :

- **Dashboard :** synthèse des matériaux et instances, stocks faibles, état du lecteur et dernières opérations.
- **Materials :** recherche, filtres, matériaux officiels/locaux et éditeur piloté par les schémas, inspiré du générateur OpenPrintTag (classification, données générales, couleurs, tags, paramètres d’impression/séchage, identifiants et champs avancés).
- **Inventory / Containers :** instances identifiées par UUID, alias, emplacements, consommation, états et historique, sans hypothèse limitée aux bobines.
- **NFC Tags :** sélection du lecteur, détection, décodage, génération, initialisation, remplacement, mise à jour Aux, progression, récupération et diagnostic.
- **Settings :** version des schémas, sources du catalogue, capacités des lecteurs, contrôle d’accès et diagnostic.

Les plans détaillés d’écriture par blocs sont masqués par défaut et accessibles en mode débogage. L’organisation du générateur officiel sert d’inspiration ; elle n’autorise pas la copie non vérifiée de son code ou de ses éléments graphiques.

## Limites des API internes proposées

Ces routes sont **des propositions**, pas des endpoints déjà développés :

| Service matériaux | Service stock | Service Web/NFC |
|---|---|---|
| `GET /api/v1/materials` | `GET /api/v1/instances` | `GET /api/v1/readers` |
| `GET /api/v1/materials/{uuid}` | `GET /api/v1/instances/{uuid}` | `POST /api/v1/nfc/read` |
| `POST /api/v1/materials` | `POST /api/v1/instances` | `POST /api/v1/nfc/generate` |
| `PUT /api/v1/materials/{uuid}` | `POST /api/v1/instances/{uuid}/movements` | `POST /api/v1/nfc/operations` |
| `GET /api/v1/schema` | `GET /api/v1/locations` | `GET /api/v1/nfc/operations/{id}` |

Les objets d’échange versionnés utilisent les champs OpenPrintTag officiels ; les métadonnées d’exploitation restent séparées. Les écritures nécessitent un identifiant d’opération/idempotence, un contrôle d’accès et un verrou exclusif sur le lecteur.

## Plan de réalisation par étapes

| Phase | Livrable | Critère d’acceptation |
|---|---|---|
| **WEB-0** | Architecture, responsabilité des données, règles UUID/alias, contrat des capacités NFC et projets d’API | Interfaces et limites documentées |
| **WEB-1** | Squelette Docker Compose à trois services, contrôles de santé, volumes et serveurs HTTP de base | Les services démarrent et communiquent en interne |
| **WEB-2** | Service matériaux avec chargeur de schémas, cache officiel, YAML sans perte et API | Matériaux de référence lisibles ; champs inconnus préservés |
| **WEB-3** | Service de stock pour instances, alias, emplacements et journal des mouvements | Plusieurs instances par matériau, y compris non-filament |
| **WEB-4** | Interface responsive inspirée du générateur, vues matériaux et stocks | Parcours ordinateur/tablette sans Fyne |
| **WEB-5** | Abstraction des lecteurs, ACR1552/PC-SC, backends NDEF/fichier | Capacités visibles ; tests de lecture réussis |
| **WEB-6** | Initialisation sûre, remplacement, mise à jour Aux et progression | Opération exclusive, sauvegarde, relecture, vérification indépendante |
| **WEB-7** | Récupération, export diagnostic et rapprochement stock/NFC | États d’erreur classés ; aucune nouvelle tentative automatique |
| **WEB-8** | Authentification, HTTPS, migration, tests d’intégration et validation tablette | Persistance, sécurité et parité fonctionnelle confirmées |

Chaque phase est développée et testée localement sur `tingeltangelbob` avant la suivante. L’application Go/Fyne actuelle reste opérationnelle pendant la migration.

## Point de départ vérifié

L’application Go existante possède déjà un codec, la gestion des matériaux, des composants YAML pilotés par schéma, un générateur d’images NFC, la lecture/écriture ACR1552, les confirmations de sécurité, la relecture des blocs, la récupération et les diagnostics. Une étiquette ISO-15693 vierge de 320 octets a été initialisée via Fyne puis vérifiée indépendamment octet par octet ; une étiquette existante a aussi été remplacée avec succès. **La plateforme Web Docker et les trois API ne sont pas encore développées.**

## Risques et décisions ouvertes

- Vérifier l’accès du conteneur au socket Linux `pcscd`, les permissions et la reconnexion du lecteur.
- Tester Web NFC selon navigateur et étiquette ; distinguer NDEF des accès aux blocs bruts.
- Préciser la dérivation officielle des UUID, les conflits d’identité et la migration des matériaux locaux.
- Définir le traitement des conflits de consommation entre étiquette et stock.
- Mettre en place authentification et HTTPS avant d’exposer des API d’écriture sur le réseau local.
- Définir sauvegardes, restauration, conservation de l’audit et mises à niveau des schémas.
- Respecter les licences du code et du design ; reprendre les principes d’interaction plutôt que copier des éléments sans vérification.

## Références

- [Spécification officielle OpenPrintTag](https://specs.openprinttag.org/#/)
- [Générateur OpenPrintTag](https://openprinttag.org/generator/)
- [Définitions OpenPrintTag lisibles par machine](https://github.com/OpenPrintTag/openprinttag-specification/tree/main/data)
- [Outils de référence OpenPrintTag](https://github.com/OpenPrintTag/openprinttag-specification/tree/main/utils)
- [Docker Compose](https://docs.docker.com/compose/)
- [API Web NFC et limites](https://developer.mozilla.org/en-US/docs/Web/API/Web_NFC_API)

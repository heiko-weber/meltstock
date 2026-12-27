# MeltStock

**Présentation du projet, fonctions actuelles et feuille de route (au 18 décembre 2026)**

[Deutsch](README-de.md) | [English](README-en.md) | [Français](README-fr.md)

## Objectif du projet

MeltStock vise à simplifier la gestion des matériaux d'impression 3D et de
leurs bobines, bouteilles ou autres contenants. La
[spécification officielle OpenPrintTag](https://specs.openprinttag.org/#/) sert
de référence pour les matériaux et les identifiants d'instances. MeltStock y
ajoute des informations opérationnelles comme l'emplacement, l'alias et les
mouvements de stock, sans les confondre avec les données NFC ou du catalogue.

## Fonctions disponibles

### Catalogue des matériaux

- Afficher les matériaux d'un catalogue OpenPrintTag fourni localement.
- Rechercher par nom de matériau et fabricant, et filtrer par classe, type et
  tags.
- Afficher des suggestions de fabricants pendant la recherche.
- Consulter les détails et les identifiants officiels des matériaux.
- Rechercher les UUID des matériaux, fabricants et emballages pour l'inscription.
- Conserver le catalogue en lecture seule : MeltStock ne modifie pas le
  catalogue officiel.

### Inventaire et stock

- Enregistrer des instances physiques à l'aide d'un `instance_uuid` officiel.
- Sélectionner le matériau associé et, facultativement, renseigner un
  `package_uuid`. Les UUID du matériau et de l'emballage sont vérifiés dans le
  catalogue actif.
- Gérer les alias et les emplacements comme des métadonnées opérationnelles
  locales.
- Ajouter ou déduire du stock en grammes au moyen de mouvements. Chaque
  mouvement doit avoir un motif et reçoit un horodatage.
- Consulter l'historique des mouvements et le solde d'une instance. Les
  mouvements qui feraient passer le solde sous zéro sont refusés.
- Filtrer l'inventaire par terme de recherche et emplacement, parcourir les
  résultats par pages et exporter l'inventaire filtré au format CSV.
- Récapituler le stock par matériau et emplacement.

Les nouvelles instances commencent actuellement à **0 g**. Le stock initial est
ensuite ajouté sous forme d'un mouvement distinct.

### NFC

- Lire et décoder des données NDEF OpenPrintTag avec Web NFC sur les appareils
  et navigateurs compatibles.
- Retrouver et mettre en évidence dans l'inventaire une instance déjà
  enregistrée grâce à son `instance_uuid`.
- Préremplir le formulaire d'inscription avec les données lues sur une
  nouvelle étiquette.
- La lecture ne modifie pas l'étiquette. MeltStock **n'écrit pas** encore sur
  les étiquettes NFC.

Un UID NFC n'est pas la même chose qu'un `instance_uuid` OpenPrintTag. Web NFC
nécessite une connexion HTTPS sécurisée. Le certificat local de MeltStock doit
également être installé comme autorité de confiance sur le téléphone.

### Interface et langues

- Un tableau de bord donne accès au catalogue et à l'inventaire.
- L'interface propose un sélecteur de langue compact en allemand, anglais et
  français.
- La traduction de l'ensemble de l'interface n'a pas encore été entièrement
  vérifiée ; certains textes visibles peuvent manquer. Les noms des matériaux
  et les valeurs du catalogue restent dans la langue des données sources
  officielles.
- Des adaptations pour les écrans de différentes tailles existent déjà, mais
  l'interface reste à optimiser sur les petits écrans, notamment l'inventaire
  et ses tableaux et formulaires larges.

## Architecture et exploitation

MeltStock repose sur trois services Go :

| Service | Responsabilité |
|---|---|
| `web` | Tableau de bord, interfaces du catalogue et de l'inventaire, relais vers les API internes |
| `materials` | Catalogue en lecture seule, recherche, détails et recherche d'UUID |
| `inventory` | Instances, métadonnées locales, stock et historique des mouvements dans SQLite |

Docker Compose démarre les services. Par défaut, l'interface web est accessible
sur le réseau local à `http://<ip-de-l-hote-docker>:8080/` ; l'adresse d'écoute
et le port peuvent être modifiés dans `.env`. Caddy fournit également un accès
HTTPS à l'aide d'une autorité de certification locale. L'adresse HTTPS et son
port sont eux aussi configurables.

Les trois conteneurs MeltStock sont publiés sur GitHub Container Registry
(GHCR) à chaque tag de version correspondant à `v*`. Pour utiliser les images
préconstruites, copiez `.env.example` vers `.env`, définissez
`MELTSTOCK_IMAGE_TAG` sur un tag comme `v0.1.0`, puis démarrez les services :

```sh
docker compose pull
docker compose up -d --no-build
```

`latest` est utilisé par défaut. Pour construire les images depuis le checkout
local, utilisez plutôt `docker compose up -d --build`. Les images ne contiennent
que les services ; le snapshot actif du catalogue et ses index doivent toujours
être présents sur l'hôte Docker. GitHub crée d'abord les nouveaux packages de
conteneurs comme privés. Pour autoriser les téléchargements publics, après le
premier workflow, passez `meltstock-web`, `meltstock-materials` et
`meltstock-inventory` à **Packages → Package settings → Change visibility →
Public**. GitHub ne permet pas de rendre privé un package déjà public.

Si des images précédentes ont créé des volumes `/data` appartenant à root et que
les services échouent avec `permission denied`, corrigez le propriétaire des
répertoires des volumes sans supprimer les données :

```sh
docker run --rm --user 0 --volumes-from meltstock-inventory-1 --entrypoint sh ghcr.io/heiko-weber/meltstock-inventory:latest -c 'chown app:app /data'
docker run --rm --user 0 --volumes-from meltstock-materials-1 --entrypoint sh ghcr.io/heiko-weber/meltstock-materials:latest -c 'chown app:app /data'
docker compose up -d
```

Ces commandes ne modifient que les répertoires racine des volumes, pas les
propriétaires des fichiers existants.

L'overlay du catalogue sélectionné, le snapshot actif et ses fichiers d'index
générés doivent être présents sur l'hôte Docker. Exportez le certificat racine
public avec la commande ci-dessous, puis installez-le sur le téléphone comme
autorité de certification de confiance :

```sh
docker compose cp https:/data/caddy/pki/authorities/local/root.crt ./meltstock-root-ca.crt
```

### Mettre à jour le catalogue

La mise à jour du catalogue s'effectue à l'aide d'un outil de maintenance sur
l'hôte Docker, et non depuis l'interface web. Le registre
`config/catalog-sources.json` permet de choisir le catalogue officiel
OpenPrintTag (`official`) ou sa version corrigée (`rosa3d-corrected`) ; la
version corrigée est sélectionnée par défaut. Cet aperçu vérifie le checkout
local existant sans récupérer de changements ni créer de snapshot :

```sh
python3 tools/prepare-catalog-source.py --source official
```

Pour effectuer la mise à jour, avancez le checkout propre sélectionné par
fast-forward et créez un snapshot validé, mais encore inactif :

```sh
python3 tools/prepare-catalog-source.py --source official --fetch --prepare
```

Remplacez `official` par `rosa3d-corrected` pour utiliser la source corrigée.
L'outil refuse les changements de schéma et les checkouts qui ne peuvent pas
être mis à jour par fast-forward. Après vérification du snapshot, remplacez
`NAME` par le nom affiché par l'outil :

```sh
python3 tools/catalog-switch.py verify --name NAME
python3 tools/catalog-switch.py activate --name NAME
docker compose up -d --force-recreate materials
```

Pour revenir en arrière, recréez également le service après le changement :

```sh
python3 tools/catalog-switch.py rollback
docker compose up -d --force-recreate materials
```

Ne partagez jamais la clé privée de l'autorité de certification (`root.key`).
MeltStock ne dispose actuellement ni d'authentification ni de gestion des
rôles. Limitez l'accès à un réseau de confiance et n'exposez pas ces ports sur
Internet.

## Évolutions à réaliser

### Prochaines étapes

1. **Améliorer l'interface mobile :** Adapter l'inventaire, les formulaires, la
   navigation et les tableaux aux petits écrans de téléphone, puis tester le
   résultat sur le Pixel 10. L'objectif est d'éviter le défilement horizontal
   inutile.
2. **Compléter les traductions :** Vérifier systématiquement tous les textes et
   messages visibles en allemand, anglais et français, puis ajouter les
   traductions manquantes.
3. **Stock initial lors de l'inscription :** Permettre de saisir une quantité
   initiale facultative au moment de l'inscription d'une instance et de
   l'enregistrer sous forme d'un mouvement d'ouverture traçable. Ce mouvement
   doit faire partie de l'inscription, sans étape intermédiaire incomplète.
4. **Assistant de configuration :** Proposer une configuration simple de l'hôte
   Docker, de l'adresse d'écoute et des ports. Aujourd'hui, ces valeurs se
   modifient dans `.env`, en dehors de l'application, puis Compose doit être
   redémarré.

### Autres évolutions prévues ou à décider

- **Écriture NFC :** N'écrire que des champs OpenPrintTag clairement définis ;
  présenter un aperçu et une sauvegarde avant l'écriture, puis relire
  l'étiquette et vérifier le résultat. Les alias, emplacements et stocks
  restent des données opérationnelles MeltStock. Aucune écriture automatique
  ou non confirmée n'est prévue.
- **Exploitation et sécurité :** Concevoir l'authentification et les droits
  d'accès, la sauvegarde et la restauration des données, ainsi que des mises à
  jour et migrations traçables avant d'envisager une utilisation hors d'un
  réseau local de confiance.
- **Autres lecteurs NFC :** Des lecteurs PC/SC dédiés pourront être ajoutés si
  de futurs besoins le justifient. Web NFC est le seul lecteur actuellement
  disponible.
- **Diagnostic et récupération :** Améliorer les messages d'erreur et ajouter
  des procédures de récupération pour le catalogue, l'inventaire et le NFC.

Les éléments de cette section ne sont pas tous réalisés ni planifiés à une date
précise. L'écriture NFC nécessite notamment une étude spécifique et des mesures
de protection explicites avant toute mise à disposition.

## Règles de gestion des données

- La spécification OpenPrintTag fait autorité pour les données des matériaux
  et des instances.
- Un `instance_uuid` identifie une instance physique ; un UID NFC est un
  identifiant différent.
- Les alias, emplacements et mouvements de stock sont des données
  opérationnelles MeltStock, et non des champs OpenPrintTag supplémentaires.
- Les données du catalogue et des étiquettes ne doivent jamais être
  silencieusement écrasées par des informations opérationnelles locales.

## Références

- [Spécification OpenPrintTag](https://specs.openprinttag.org/#/)
- [Générateur OpenPrintTag](https://openprinttag.org/generator/)
- [Schémas OpenPrintTag lisibles par machine](https://github.com/OpenPrintTag/openprinttag-specification/tree/main/data)
- [Docker Compose](https://docs.docker.com/compose/)

# Instalyo sur GitHub Pages

Ce dossier est un dépôt GitHub prêt à l'emploi. Une fois envoyé sur GitHub :

- le site est publié **gratuitement**, en HTTPS, sur `https://VOTRE-NOM.github.io/instalyo/`
  (ou sur votre domaine, par ex. `instalyo.com`) ;
- chaque nuit, GitHub met à jour **tout seul** les numéros de version et récupère les **logos manquants** ;
- les demandes d'ajout arrivent **dans votre boîte e-mail** grâce à Formspree.

Ce qui reste sur votre PC : l'administration (catalogue, packs, apparence). Vous modifiez, vous publiez,
et le site est à jour deux minutes plus tard.

---

## Étape 1 : mettre le dossier sur GitHub (10 minutes, une seule fois)

1. Créez un compte gratuit sur **github.com**.
2. Installez **GitHub Desktop** (desktop.github.com) et connectez-vous avec ce compte.
3. Dans GitHub Desktop : **File → Add local repository**, choisissez ce dossier
   (`instalyo-github`). Il propose de « créer un dépôt » : acceptez (**create a repository**).
4. Cliquez sur **Publish repository**. **Décochez « Keep this code private »** (GitHub Pages gratuit
   exige un dépôt public ; aucune donnée privée n'y est : ni e-mails, ni mots de passe).

## Étape 2 : activer le site (2 minutes, une seule fois)

1. Sur github.com, ouvrez votre dépôt **instalyo**.
2. **Settings → Pages → Build and deployment → Source : GitHub Actions**.
3. Onglet **Actions** → **Publier le site** → **Run workflow**.
4. Au bout de 3 à 5 minutes (la première fois, les logos sont récupérés), le site est en ligne :
   l'adresse s'affiche dans **Settings → Pages**.

## Étape 3 : recevoir les demandes d'ajout par e-mail (5 minutes)

1. Créez un compte gratuit sur **formspree.io**, puis **New Form**.
2. Copiez l'adresse du formulaire, du type `https://formspree.io/f/abcdwxyz`.
3. Sur github.com, ouvrez le fichier **reglages.json**, cliquez sur le crayon ✏️, et collez l'adresse :
   ```json
   { "formulaire": "https://formspree.io/f/abcdwxyz", "domaine": "" }
   ```
4. **Commit changes**. Le site se republie tout seul.

La formule gratuite de Formspree accepte 50 demandes par mois.

## Étape 4 (facultatif) : votre domaine instalyo.com

1. Dans **reglages.json**, mettez `"domaine": "instalyo.com"`.
2. Chez votre registrar (OVH, Gandi…), dans la zone DNS du domaine, créez 4 enregistrements **A** pour `@` :
   `185.199.108.153`, `185.199.109.153`, `185.199.110.153`, `185.199.111.153`,
   et un **CNAME** pour `www` vers `VOTRE-NOM.github.io`.
3. **Settings → Pages → Custom domain** : `instalyo.com`, **Save**, puis cochez **Enforce HTTPS**
   dès que GitHub le propose (quelques minutes à quelques heures).

---

## Gérer le site au quotidien

1. Double-cliquez sur **Administrer-le-site** (dans ce dossier, sur votre PC).
   L'administration s'ouvre dans votre navigateur : logiciels, logos, catégories, packs, apparence.
   Un aperçu du site tourne sur http://localhost:8080.
2. Faites vos modifications, puis fermez la fenêtre noire.
3. Dans **GitHub Desktop** : écrivez un petit résumé, **Commit to main**, puis **Push origin**.
4. Deux minutes plus tard, le site en ligne est à jour.

Astuce : si vous ajoutez un logiciel sans logo, la publication le cherche toute seule sur son site
officiel. Pour un logiciel dont la page est sur GitHub ou SourceForge, ajoutez le logo à la main
(bouton « Choisir une icône »).

## Ce qui change par rapport à la version « serveur »

| Fonction | GitHub Pages | Serveur (dossier `dist`, voir LISEZMOI) |
|---|---|---|
| Catalogue, packs, recherche, installateur .exe | oui | oui |
| Versions et logos à jour | chaque nuit | chaque jour |
| Demandes d'ajout | par e-mail (Formspree) | dans l'admin + e-mails automatiques |
| Administration | sur votre PC, puis publication | en direct depuis Instalyo-Admin.exe |
| Statistiques de visites | non | oui |
| Coût | gratuit | environ 5 € par mois |

Quand le site grandit, passez à la version serveur : le catalogue (`data/site.json` et `data/icons`)
se reprend tel quel.

## Contenu du dossier

| Élément | Rôle |
|---|---|
| `data/site.json` | le catalogue, les catégories, les packs, l'apparence |
| `data/icons/` | les logos |
| `reglages.json` | adresse du formulaire et domaine |
| `Administrer-le-site.bat` | ouvre l'administration sur votre PC |
| `outils/` | le programme utilisé par l'administration |
| `cmd/` | le code source (utilisé par GitHub pour construire le site) |
| `.github/workflows/publier.yml` | la publication automatique |

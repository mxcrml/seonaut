# SEOnaut aux couleurs d'Astralrank

Ce dépôt est un fork de [StJudeWasHere/seonaut](https://github.com/StJudeWasHere/seonaut) (licence MIT, conservée dans `LICENSE`). La branche `main` contient le code officiel et nos modifications par-dessus. Coolify déploie `main` à chaque push.

## Ce qui change par rapport à l'officiel

| Modification | Fichiers | Type |
| --- | --- | --- |
| Inscription limitée au premier compte | `internal/services/signup_policy.go`, `internal/repository/user_count.go`, `internal/routes/signup_guard.go` | nouveaux fichiers |
| Branchement de la règle d'inscription | `internal/routes/app.go` (2 lignes `// Astralrank`) | modifié |
| Thème Astralrank (Jour / Nuit) | `web/css/astralrank.css`, généré depuis `astralrank/astralrank.css.in` | nouveau fichier |
| Import du thème | `web/css/style.css` (1 ligne) | modifié |
| Polices Instrument Sans et Geist Mono (SIL OFL 1.1) | `web/fonts/*-Variable.woff2`, `web/fonts/OFL-*.txt` | nouveaux fichiers |
| Logo, symbole, avatar | `astralrank/brand/*.svg` | nouveaux fichiers |
| Favicon | `web/static/favicon.ico` | remplacé |
| Couleurs et police des graphiques | `web/templates/charts/*.html` (codes couleur, `Geist Mono`) | modifié |
| Pied de page | `web/templates/footer.html` | modifié |
| Déploiement Coolify | `docker-compose.coolify.yml` | nouveau fichier |
| Synchronisation hebdomadaire | `.github/workflows/sync-upstream.yml` | nouveau fichier |

Règle : on préfère ajouter un fichier plutôt que modifier un fichier officiel. Chaque ligne modifiée dans un fichier officiel est une source de conflit possible à la prochaine mise à jour.

## Inscription

La variable `SEONAUT_SIGNUP_ENABLED` (dans Coolify, onglet Environment Variables) décide qui peut créer un compte :

- vide (par défaut) : inscription possible tant qu'aucun compte n'existe, puis fermée ;
- `true` : inscription ouverte, par exemple le temps d'inviter quelqu'un ;
- `false` : inscription fermée.

Quand l'inscription est fermée, `/signup` renvoie vers `/signin`. Le lien « Sign up » est masqué en CSS sur la page de connexion. Pour inviter quelqu'un, passez la variable à `true`, redémarrez, envoyez le lien `/signup`, puis videz la variable.

## Modifier le thème

1. Modifiez `astralrank/astralrank.css.in` (jetons en haut, composants ensuite).
2. Lancez `python3 astralrank/build-theme.py` : il régénère `web/css/astralrank.css` avec les logos intégrés.
3. Poussez sur `main` : Coolify reconstruit l'image.

Les valeurs viennent du design system Astralrank (Jour pour `light`, Nuit pour `dark`). Le thème par défaut des nouveaux comptes est réglé par `SEONAUT_UI_THEME` (`light`).

## Mises à jour de l'officiel

Le workflow `Sync upstream` tourne chaque lundi à 04:17 UTC, ou à la main depuis l'onglet Actions :

- pas de nouveauté : rien ne se passe ;
- fusion sans conflit : `go vet` et `go test` passent, la fusion est poussée sur `main`, Coolify redéploie ;
- conflit : une pull request `sync/upstream-…` est ouverte, la production ne bouge pas. On résout le conflit dans la PR puis on la fusionne.

## Sauvegarde

Une tâche planifiée Coolify (« Sauvegarde MySQL », tous les jours à 03:41 UTC) écrit un dump de la base dans le volume `seonaut-backups` du conteneur `mysql` : un fichier par jour de la semaine (`/backups/seonaut-1.sql` le lundi … `seonaut-7.sql` le dimanche), soit 7 jours d'historique. Le dump du lundi précède la synchronisation de 04:17. Ces fichiers restent sur le serveur : ils protègent d'une mise à jour ratée, pas d'une perte du serveur.

Restaurer un dump (exemple avec celui du lundi), depuis le terminal du conteneur `mysql` dans Coolify :

    mysql -u root -p"$MYSQL_ROOT_PASSWORD" seonaut < /backups/seonaut-1.sql

## Migrations

Les migrations de base de données officielles (`migrations/`) s'appliquent seules au démarrage. N'ajoutez jamais de migration de notre côté : sa numérotation entrerait en collision avec celle de l'officiel.

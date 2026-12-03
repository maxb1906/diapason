# Diapason (nom provisoire)

**Diagnostic audio et visio d'un poste Windows** — outil de la suite de dépannage **Casse**. Lecture seule, GPL-3.0, FR/NL/EN.

Répond à « on ne m'entend pas », « je n'entends rien », « ma caméra ne marche pas dans Teams » :

- périphériques audio (sortie, entrée, état, périphérique **par défaut** et **de communication**) ;
- caméras et périphériques multimédia (codes d'erreur du Gestionnaire de périphériques) ;
- confidentialité caméra/micro (poste, utilisateur, applications de bureau, stratégies, refus par application) et **application qui tient la caméra** ;
- casque Bluetooth en mode mains-libres (son « téléphone ») ;
- services Audiosrv, AudioEndpointBuilder, FrameServer, bthserv ;
- caches Teams, Zoom, Webex (renvoi vers Purge) ;
- interface graphique : vumètre du micro, aperçu de la caméra, test gauche/droite des haut-parleurs, résultats notés dans le rapport.

## Utilisation

Double-clic : interface graphique. En ligne de commande :

```bat
diapason check --html rapport.html --ticket -
diapason suite info --json
diapason suite run --profile bilan --out C:\t\o --data C:\t\d
```

Codes de sortie du contrat v2 des suites : 0 OK · 1 avertissements · 2 problèmes · 3 erreur · 4 interrompu · 5 droits · 7 mauvaise utilisation.
Données : `diapason-data\` à côté de l'exe (ou `--data`).

## Développement

```sh
make all       # gofmt, vet (Linux + Windows), tests (dont conformité socle), lint, exe windows amd64/arm64
make locales   # régénère internal/loc/locales depuis i18n/tool.py
```

Module `github.com/maxb1906/diapason`, `replace ../../socle` tant que le dépôt vit dans `pistes/nouveaux`.
Cadrage : `docs/cadrages/diapason.md` de l'espace pistes. Recette Windows : [docs/RECETTE.md](docs/RECETTE.md).

*EN — Audio and video-call troubleshooting for Windows (Casse suite), read-only. NL — Diagnose van audio en videobellen op Windows (Casse-suite), alleen lezen.*

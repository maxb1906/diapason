# Recette Diapason sur VM / poste Windows

## Généralités
- [ ] `diapason suite info --json` : contrat 2, profil `bilan`, domaine `audio-visio`.
- [ ] `diapason suite run --profile bilan --out C:\t\o --data C:\t\d --lang nl` : NDJSON, `result.json` v2 résumé NL, rien hors `C:\t`.
- [ ] Double-clic : interface FR ; passage NL puis EN.
- [ ] `diapason check --nope` → code 7.

## Collecte (poste réel avec son et caméra)
- [ ] Sorties et entrées listées avec les mêmes noms que Paramètres > Son ; le périphérique par défaut et celui de communication sont les bons (sinon : limite « au mieux » confirmée, revoir `Role:n`).
- [ ] Désactiver le micro dans Paramètres > Son → constat « périphérique désactivé » ; tout désactiver → « aucun micro actif ».
- [ ] Casque Bluetooth : micro du casque utilisé dans un appel → constat mains-libres.
- [ ] Caméra désactivée dans le Gestionnaire de périphériques → code 22 ; pilote retiré → code 28.
- [ ] Confidentialité : refuser la caméra (utilisateur), puis les applications de bureau, puis Teams seul → constats correspondants.
- [ ] Caméra ouverte dans l'application Caméra puis bilan → « caméra en cours d'utilisation par … ».
- [ ] Arrêter Audiosrv (admin) → « service arrêté ».
- [ ] Teams installé : taille du cache affichée.
- [ ] Vérifier que les champs WMI `Present` et `PNPClass` existent sur Windows 10 (sinon : requête à adapter).

## Interface graphique
- [ ] Onglet Tests : vumètre réagit à la voix ; aperçu caméra ; bip gauche puis droite. WebView2 demande l'autorisation (ou refus expliqué).
- [ ] Notes « fonctionne / ne fonctionne pas » reprises dans le rapport au bilan suivant.

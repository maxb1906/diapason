# Avancement — Diapason

- 2026-12-03 : v1 — collecte (MMDevices, PnP WMI, confidentialité, services, caches de visio), analyse (16 règles), CLI `check`, profil suite `bilan`, GUI (bilan + tests micro/caméra/haut-parleurs), FR/NL/EN, conformité socle verte. Validé par compilation : collecte Windows → docs/RECETTE.md.

## Limites connues
- Périphérique par défaut déduit des horodatages `Role:n` du registre (pas d'appel COM IMMDeviceEnumerator).
- Application « en cours d'utilisation » déduite de `LastUsedTimeStop = 0`.
- Pas de lecture des réglages internes de Teams/Zoom ; pas de qualité réseau des appels (→ Jalon).

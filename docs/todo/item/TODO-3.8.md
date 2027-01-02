# TODO-3.8 — Accès direct : UPnP, guide de la box, test depuis internet ; y compris le port UDP 51820 du VPN WireGuard quand il est installé (TODO-4.6)

- **Section du TODO** : 3. Étape 2 — Internet (7)
- **Lot** : LOT-12
- **Dépend de** : aucune

## Objectif

Accès direct : UPnP, guide de la box, test depuis internet ; y compris le port UDP 51820 du VPN WireGuard quand il est installé (TODO-4.6). Fait (spécification 7.2) : paquet `internal/upnp` (SSDP, description XML, AddPortMapping/DeletePortMapping/GetExternalIPAddress/GetSpecificPortMappingEntry en SOAP, bibliothèque standard), avec accord de l'administrateur, bail d'une heure renouvelé, ports des services sans page web compris, retrait propre ; carte « Accès depuis internet » ; guide pour Livebox, Freebox, SFR et Bbox ([guide](../../guide-utilisateur.md#ouvrir-les-ports)) ; test de ce que le Pi peut vérifier seul (adresse publique, box, adresse partagée par le fournisseur, DNS, ports) puis essai en 4G proposé ; tests Go avec une fausse box (httptest et faux SSDP).

## Critères d'acceptation

depuis un téléphone en 4G, un service du Pi joignable par UPnP (box réelle : Livebox, Freebox…) ou par la redirection de la box suivie dans le guide ; test d'accès dans la console juste sur une vraie box ; port UDP 51820 avec WireGuard ; ports refermés au retrait de l'accord.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Sous-points

- [~] NAT-PMP / PCP (box et routeurs sans UPnP-IGD). Fait le 2026-11-30 (spécification 7.2, paquet `internal/natpmp`, bibliothèque standard) : repli quand aucune box ne répond en UPnP, PCP d'abord (RFC 6887, option PREFER_FAILURE, nonce gardé dans `<données>/pcp-nonce`) puis NAT-PMP (RFC 6886), vers la passerelle par défaut du Pi (adresse privée seulement) ; mêmes garanties que l'UPnP (accord de l'administrateur, bail d'une heure renouvelé, plus tôt si la box accorde moins, port déjà pris par un autre appareil signalé et le port proposé à la place retiré, ports refermés au retrait de l'accord) ; tests Go avec une fausse box NAT-PMP et PCP (`internal/natpmp`). Reste : essai sur un vrai Pi avec une box sans UPnP (box Apple, routeur avec NAT-PMP ou PCP) ; demande une version.
- [ ] Vrai test depuis l'extérieur par le service d'adresses du projet (rappel de l'adresse publique sur le port 443), à décider avec TODO-3.5.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».

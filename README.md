Ce projet a été réalisé dans le cadre du cours de programmation Go avec pour objectif d’implémenter progressivement plusieurs briques fonctionnelles (FileOps, WebOps, ProcOps, SecureOps).
L’approche suivie respecte strictement les consignes du cours tout en intégrant des recherches personnelles afin de renforcer la robustesse, la lisibilité et l’évolutivité du code.

Le projet est actuellement fonctionnel jusqu’au niveau 16/20 et j’ai volontairement entamé le niveau 18/20, notamment sur la partie configuration JSON et sécurisation.

Organisation de mon travail:
L’architecture du projet est volontairement modulaire, chaque domaine fonctionnel étant isolé dans son propre package afin de :
séparer clairement les responsabilités,
améliorer la lisibilité du code, d'ou mon regroupement et menus et sous menus pour eviter de surcharger le main.go principale et surtout ameliorer le flux d'execution 
-tout mes fichiers dans le repertoires /out sont generés automatiquement après mes tests

Gestion des dépendances (go.mod / go.sum)

Mon projet utilise le système de modules Go :
--go.mod définit explicitement les dépendances nécessaires (ex : goquery).
__go.sum garantit l’intégrité et la reproductibilité du projet en verrouillant les hashes des dépendances.
ce qui justifie mon execution constante de la fonction "go mod tidy"

Actuellement je me prépares  pour SecureOps, droits et verrouillage () Darry Wilfried Kanyep fonkou

Remerciements
Merci pour ce cours clair et progressif, qui permet de monter réellement en compétence sur Go, aussi bien sur la syntaxe que sur l’architecture logicielle et les bonnes pratiques professionnelles.
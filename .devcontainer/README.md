# Données persistantes

Au démarrage, le devcontainer installe `migrate` version 4.20.1 si nécessaire.

Les volumes Docker du devcontainer conservent les sessions Copilot, les
données utilisateur VS Code distantes (dont les conversations qui y sont
stockées) et les historiques Bash et zsh entre les rebuilds. zsh est le shell
par défaut ; son historique est écrit au lancement de chaque commande.
L'historique Bash existant reste disponible séparément et est écrit à chaque
invite Bash ; une commande encore en cours peut donc être absente.

Les données existantes dans un conteneur créé avant l'ajout de ces volumes ne
sont pas automatiquement migrées. Les conversations stockées localement par
VS Code restent gérées par l'installation locale de VS Code.

Ces volumes peuvent contenir des informations sensibles, notamment des
conversations et des commandes. Leur suppression efface les données qu'ils
contiennent ; un rebuild normal ne les supprime pas.

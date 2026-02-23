# My Pokepack

application web en Go permettant à
des utilisateurs de collectionner des cartes Pokémon virtuelles via un système
d’ouverture de boosters.

## 🚀 Installation

1. Cloner le projet

git clone https://github.com/ton-repo/my-poke-pack.git
cd my-poke-pack

2. Lancer le serveur

go run main.go

3. Ouvrir dans le navigateur

http://localhost:8080/auth?mode=login

## 🛠️ Technologies

- Go (Golang)
- net/http
- html/template
- sync (Mutex)
- crypto/rand (sessions sécurisées)
- PokeAPI (API externe)

## 📦 Fonctionnalités

- Inscription / Connexion utilisateur
- Gestion de session via cookie sécurisé
- Ouverture de booster (3 Pokémon aléatoires)
- Appel API vers PokeAPI
- Ajout automatique des cartes à la collection
- Affichage du dashboard utilisateur

## 🎨 Maquettes

![Maquette du projet](/assets/Capture%20d’écran%202026-02-23%20115335.png)

## 👨‍💻 Auteurs

- RODRIGUES Lucas
- NAGUL Anthony
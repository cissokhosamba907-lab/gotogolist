# Todo API

API REST Go avec PostgreSQL/pgx, comptes utilisateurs, mots de passe hashés avec bcrypt et JWT.

## Structure

```text
.
├── cmd/
│   ├── api/main.go              # point d'entrée serveur HTTP
│   ├── migrate/main.go          # exécution des migrations SQL
│   └── promote/main.go          # promotion d'un compte en admin
├── internal/
│   ├── config/config.go         # chargement .env / variables d'environnement
│   ├── database/
│   │   ├── database.go          # connexion pgxpool
│   │   ├── migrate.go           # moteur de migrations (schema_migrations)
│   │   └── migrations/          # fichiers SQL versionnés
│   ├── model/                   # types User et Todo
│   └── server/
│       ├── web.go               # rendu html/template + assets embarqués
│       ├── admin.go             # API et middleware admin
│       ├── templates/           # index.html et admin.html
│       └── static/              # app.js, admin.js et style.css
├── .env.example
└── go.mod
```

## Configuration

1. Créez une base PostgreSQL (par défaut `todo_db`).
2. Copiez `.env.example` vers `.env` et renseignez `DATABASE_URL`, `JWT_SECRET` et `PORT`. Le fichier `.env` est chargé automatiquement via `godotenv` (recherché depuis le dossier courant et ses parents).

## Migrations

```sh
go run ./cmd/migrate
```

Les migrations en attente dans `internal/database/migrations` sont appliquées dans l'ordre et enregistrées dans la table `schema_migrations`.

## Authentification

- Access token JWT HS256 valable 15 minutes, stocké dans `localStorage` et envoyé en `Authorization: Bearer`.
- Refresh token opaque (7 jours), stocké **haché** dans la table `refresh_tokens` et transmis dans un cookie `HttpOnly` (`Path=/auth`, `SameSite=Lax`).
- `POST /auth/refresh` fait tourner le refresh token (l'ancien devient invalide) et renvoie un nouvel access token ; l'UI tente automatiquement un refresh sur une réponse 401.
- `POST /auth/logout` révoque le refresh token en base et efface le cookie.

## Tests

```sh
go vet ./...
go build ./...
go test ./...
```

Tests unitaires : chargement `.env`/config, génération et validation JWT, middleware d'authentification, hachage/rotation des cookies de refresh, réponses JSON, UUID et rendu des pages/assets.

## Lancer l'API

```sh
go run ./cmd/api
```

## Interface web

Ouvrez `http://localhost:8080/` pour la présentation de Todo App. Cliquez sur « Commencer gratuitement » ou « Connexion » pour accéder à l'interface à `http://localhost:8080/app` : le JavaScript appelle l'API en `fetch` (token JWT stocké dans `localStorage`). Les comptes admin accèdent à `http://localhost:8080/admin`.

## Rôles

Chaque compte a un rôle `user` (par défaut) ou `admin`. Pour promouvoir un compte existant :

```sh
go run ./cmd/promote -email=admin@example.com
```

## Routes

- `GET /` — page de présentation
- `GET /app` — interface web de connexion et gestion des tâches
- `GET /admin` — page d'administration (réservée aux admins via l'API)
- `GET /static/*` — assets embarqués (`app.js`, `admin.js`, `style.css`)
- `POST /signup` — corps: `{"email":"user@example.com","password":"secret123"}` (renvoie `token` + cookie refresh)
- `POST /login` — corps: `{"email":"user@example.com","password":"secret123"}` (renvoie `token` + cookie refresh)
- `POST /auth/refresh` — cookie `refresh_token` requis ; renvoie un nouvel access token
- `POST /auth/logout` — révoque le refresh token et efface le cookie
- `GET /me` — utilisateur courant (id, email, rôle)
- `GET /todos` — bearer token requis
- `POST /todos` — corps: `{"title":"Ma tâche","description":"Description"}`
- `GET /todos/{id}` — bearer token requis
- `PUT /todos/{id}` — JSON optionnel: `title`, `description`, `completed`
- `DELETE /todos/{id}` — bearer token requis

### Admin (rôle admin requis)

- `GET /admin/users` — utilisateurs + nombre de tâches
- `PUT /admin/users/{id}/role` — corps: `{"role":"user"|"admin"}`
- `DELETE /admin/users/{id}` — supprime le compte et ses tâches
- `GET /admin/todos` — toutes les tâches avec leur propriétaire
- `DELETE /admin/todos/{id}` — supprime n'importe quelle tâche

Les tâches sont strictement isolées par utilisateur grâce à l'identifiant JWT et aux clauses `WHERE user_id = $n`. Le rôle est vérifié en base à chaque requête admin ; un admin ne peut ni se rétrograder ni supprimer son propre compte.

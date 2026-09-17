# datenight
an app for planning where to go eat for date nights. 

## Development

### Backend (Go + Postgres)

Requires Docker (DB runs in a container) and Go.

```sh
make db-up           # start Postgres
make migrate-up      # apply schema + seed migrations
make run             # API on http://localhost:8080
```

`make db-down` stops the DB. Health check: `curl http://localhost:8080/healthz`.

### Frontend (React + TypeScript + Vite)

Requires Node.

```sh
make frontend-install   # npm install (first time)
make frontend-run       # dev server on http://localhost:5173
```

The Vite dev server proxies `/api/*` to the backend, so both processes must be
running. In two terminals: `make run` and `make frontend-run`.

### API (current)

```
GET    /healthz
GET    /api/restaurants
GET    /api/restaurants/{id}
POST   /api/restaurants
PUT    /api/restaurants/{id}
DELETE /api/restaurants/{id}
GET    /api/date-plans
GET    /api/date-plans/{id}
POST   /api/date-plans
PUT    /api/date-plans/{id}
DELETE /api/date-plans/{id}
DELETE /api/date-plans/{id}/stops/{stopId}
```

`GET /api/restaurants` accepts optional filters:

```
?q=cozy                  free text over name, cuisine, neighborhood, notes
&cuisine=italian         cuisine match
&lat=41.8781&lon=-87.6298&within_miles=10
                         distance filter (all three together);
                         results are ordered by distance and include distance_miles
```

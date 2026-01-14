# AstarTrail

AstarTrail finds the shortest path on a grid using A* search.

## Quick start

```bash
go run main.go
```

Open http://localhost:5173

## API

- POST `/api/path` `{ "grid": "0,0,0\n0,X,0\n0,0,0", "start": [0,0], "end": [2,2] }`


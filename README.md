# Grid Pathfinder

![Go](https://img.shields.io/badge/Go-1.21%2B-00ADD8?logo=go&logoColor=white)

A small interactive pathfinding app that uses the A* algorithm to find a shortest route through a grid. Use it to explore how obstacles affect a path, or call the same solver through its HTTP API.

## Run locally

```bash
git clone https://github.com/httpEduardo/grid-pathfinder.git
cd grid-pathfinder
go run .
```

Open [http://localhost:5173](http://localhost:5173), edit the grid, and select start and end coordinates. Use `0` for an open cell and `X` for an obstacle.

## API

Send a `POST` request to `/api/path` with a newline-separated grid and `[row, column]` coordinates:

```json
{
  "grid": "0,0,0\n0,X,0\n0,0,0",
  "start": [0, 0],
  "end": [2, 2]
}
```

The response includes the route as a list of grid coordinates and its cost. If no route is available, the solver returns an empty path.

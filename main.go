package main

import (
    "encoding/json"
    "log"
    "math"
    "net/http"
    "os"
    "path/filepath"
    "strconv"
    "strings"
)

type Point struct {
    R int `json:"r"`
    C int `json:"c"`
}

type PathRequest struct {
    Grid  string   `json:"grid"`
    Start []int    `json:"start"`
    End   []int    `json:"end"`
}

type PathResponse struct {
    Path []Point `json:"path"`
    Cost int     `json:"cost"`
}

type Node struct {
    P     Point
    G     int
    F     int
    Prev  *Node
}

func parseGrid(text string) [][]int {
    lines := strings.Split(text, "\n")
    grid := make([][]int, 0)
    for _, line := range lines {
        line = strings.TrimSpace(line)
        if line == "" {
            continue
        }
        parts := strings.Split(line, ",")
        row := make([]int, 0, len(parts))
        for _, part := range parts {
            cell := strings.TrimSpace(part)
            if strings.ToUpper(cell) == "X" {
                row = append(row, 1)
                continue
            }
            if cell == "" {
                row = append(row, 0)
                continue
            }
            val, err := strconv.Atoi(cell)
            if err != nil {
                row = append(row, 0)
            } else {
                if val != 0 {
                    row = append(row, 1)
                } else {
                    row = append(row, 0)
                }
            }
        }
        grid = append(grid, row)
    }
    return grid
}

func heuristic(a, b Point) int {
    return int(math.Abs(float64(a.R-b.R)) + math.Abs(float64(a.C-b.C)))
}

func neighbors(p Point, rows, cols int) []Point {
    candidates := []Point{{p.R - 1, p.C}, {p.R + 1, p.C}, {p.R, p.C - 1}, {p.R, p.C + 1}}
    results := make([]Point, 0, 4)
    for _, c := range candidates {
        if c.R >= 0 && c.R < rows && c.C >= 0 && c.C < cols {
            results = append(results, c)
        }
    }
    return results
}

func astar(grid [][]int, start, end Point) ([]Point, int) {
    rows := len(grid)
    if rows == 0 {
        return nil, 0
    }
    cols := len(grid[0])
    open := []*Node{{P: start, G: 0, F: heuristic(start, end)}}
    visited := map[Point]int{start: 0}

    for len(open) > 0 {
        bestIdx := 0
        for i := range open {
            if open[i].F < open[bestIdx].F {
                bestIdx = i
            }
        }
        current := open[bestIdx]
        open = append(open[:bestIdx], open[bestIdx+1:]...)

        if current.P == end {
            path := []Point{}
            for node := current; node != nil; node = node.Prev {
                path = append([]Point{node.P}, path...)
            }
            return path, current.G
        }

        for _, n := range neighbors(current.P, rows, cols) {
            if grid[n.R][n.C] == 1 {
                continue
            }
            g := current.G + 1
            if prev, ok := visited[n]; ok && g >= prev {
                continue
            }
            visited[n] = g
            node := &Node{P: n, G: g, F: g + heuristic(n, end), Prev: current}
            open = append(open, node)
        }
    }
    return nil, 0
}

func handlePath(w http.ResponseWriter, r *http.Request) {
    var req PathRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "invalid json", http.StatusBadRequest)
        return
    }
    grid := parseGrid(req.Grid)
    if len(req.Start) < 2 || len(req.End) < 2 {
        http.Error(w, "start/end required", http.StatusBadRequest)
        return
    }
    start := Point{R: req.Start[0], C: req.Start[1]}
    end := Point{R: req.End[0], C: req.End[1]}
    path, cost := astar(grid, start, end)
    resp := PathResponse{Path: path, Cost: cost}
    w.Header().Set("Content-Type", "application/json")
    _ = json.NewEncoder(w).Encode(resp)
}

func main() {
    mux := http.NewServeMux()
    mux.HandleFunc("/api/path", handlePath)
    webDir := filepath.Join(".", "web")
    mux.Handle("/", http.FileServer(http.Dir(webDir)))

    port := "5173"
    if val := os.Getenv("PORT"); val != "" {
        port = val
    }
    log.Printf("Grid Pathfinder running at http://localhost:%s", port)
    log.Fatal(http.ListenAndServe(":"+port, mux))
}

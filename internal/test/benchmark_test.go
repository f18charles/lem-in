package test

import (
    "testing"
    "learn.zone01kisumu.ke/git/fcharles/lem-in/internal/nest"
    "learn.zone01kisumu.ke/git/fcharles/lem-in/internal/solver"
)

func BenchmarkFindAllPaths(b *testing.B) {
    n := createComplexNest(20)
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        solver.FindAllPaths(n)
    }
}

func BenchmarkDistributeAnts(b *testing.B) {
    paths := solver.CreateTestPaths([]int{3, 4, 5, 6, 7, 8, 9, 10})
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        solver.DistributeAnts(paths, 1000)
    }
}

func BenchmarkAntMigration(b *testing.B) {
    n := createComplexNest(50)
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        solver.AntMigration(n)
    }
}

func createComplexNest(ants int) *nest.Nest {
    n := nest.NewNest(ants, nil, nil)
    
    start := n.AddRoom("start", 0, 0)
    
    // Create a complex network
    nodes := make([]*nest.Room, 10)
    for i := 0; i < 10; i++ {
        nodes[i] = n.AddRoom(string(rune('A'+i)), i+1, 0)
    }
    
    end := n.AddRoom("end", 11, 0)
    
    n.StartRoom = start
    n.EndRoom = end
    
    // Connect in a mesh
    n.AddTunnel("start", nodes[0])
    for i := 0; i < 9; i++ {
        n.AddTunnel(nodes[i].Name, nodes[i+1])
    }
    n.AddTunnel(nodes[9].Name, end)
    
    // Add cross connections
    for i := 0; i < 9; i++ {
        n.AddTunnel(nodes[i].Name, end)
    }
    
    return n
}
package main

import (
    "fmt"
    "os"
    "path/filepath"
    "strings"
)

func main() {
    if len(os.Args) < 2 {
        fmt.Println("Uso: go run . <archivo_entrada>")
        fmt.Println("Ejemplo: go run . input/mlq026.txt")
        return
    }

    inputFile := os.Args[1]

    // Cargar procesos
    processes, err := LoadProcessesFromFile(inputFile)
    if err != nil {
        fmt.Printf("Error al leer archivo: %v\n", err)
        return
    }

    fmt.Printf("✓ Cargados %d procesos desde %s\n\n", len(processes), inputFile)

    // Crear scheduler
    scheduler := NewScheduler()
    for _, p := range processes {
        scheduler.AddProcess(p)
    }

    // Ejecutar simulación
    scheduler.Run()

    // Ordenar por label
    scheduler.SortCompleted()

    // Calcular promedios
    avgWT, avgCT, avgRT, avgTAT := scheduler.GetAverages()

    // Generar archivo de salida
    baseName := filepath.Base(inputFile)
    outputFile := "output/" + strings.Replace(baseName, ".txt", "_output.txt", 1)

    // Crear carpeta output si no existe
    os.MkdirAll("output", 0755)

    err = WriteOutput(outputFile, scheduler.Completed, avgWT, avgCT, avgRT, avgTAT)
    if err != nil {
        fmt.Printf("Error al escribir salida: %v\n", err)
        return
    }

    fmt.Printf("\n✓ Resultados guardados en: %s\n", outputFile)
    fmt.Printf("\n📊 Métricas Promedio:\n")
    fmt.Printf("   WT  = %.1f\n", avgWT)
    fmt.Printf("   CT  = %.1f\n", avgCT)
    fmt.Printf("   RT  = %.1f\n", avgRT)
    fmt.Printf("   TAT = %.1f\n", avgTAT)
}

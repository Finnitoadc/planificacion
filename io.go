package main

import (
    "bufio"
    "fmt"
    "os"
    "strconv"
    "strings"
)

// LoadProcessesFromFile lee procesos desde un archivo
func LoadProcessesFromFile(filename string) ([]*Process, error) {
    file, err := os.Open(filename)
    if err != nil {
        return nil, err
    }
    defer file.Close()

    var processes []*Process
    scanner := bufio.NewScanner(file)

    for scanner.Scan() {
        line := strings.TrimSpace(scanner.Text())
        
        // Ignorar líneas vacías y comentarios
        if line == "" || strings.HasPrefix(line, "#") {
            continue
        }

        parts := strings.Split(line, ";")
        if len(parts) != 5 {
            continue
        }

        label := strings.TrimSpace(parts[0])
        burst, _ := strconv.Atoi(strings.TrimSpace(parts[1]))
        arrival, _ := strconv.Atoi(strings.TrimSpace(parts[2]))
        queueID, _ := strconv.Atoi(strings.TrimSpace(parts[3]))
        priority, _ := strconv.Atoi(strings.TrimSpace(parts[4]))

        p := NewProcess(label, burst, arrival, queueID, priority)
        processes = append(processes, p)
    }

    if err := scanner.Err(); err != nil {
        return nil, err
    }

    return processes, nil
}

// WriteOutput escribe los resultados al archivo de salida
func WriteOutput(filename string, processes []*Process, avgWT, avgCT, avgRT, avgTAT float64) error {
    file, err := os.Create(filename)
    if err != nil {
        return err
    }
    defer file.Close()

    writer := bufio.NewWriter(file)
    
    // Encabezado
    fmt.Fprintln(writer, "# etiqueta; BT; AT; Q; Pr; WT; CT; RT; TAT")
    
    // Procesos
    for _, p := range processes {
        fmt.Fprintln(writer, p.String())
    }
    
    // Promedios
    fmt.Fprintf(writer, "WT=%.1f; CT=%.1f; RT=%.1f; TAT=%.1f;\n", 
        avgWT, avgCT, avgRT, avgTAT)

    return writer.Flush()
}
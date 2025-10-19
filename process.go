package main

import "fmt"

// Process representa un proceso en el sistema
type Process struct {
    Label      string
    BurstTime  int
    Arrival    int
    QueueID    int
    Priority   int
    Remaining  int
    StartTime  *int // nil si no ha empezado
    FinishTime int

    // Métricas
    WaitingTime    int
    ResponseTime   int
    TurnaroundTime int
}

// NewProcess crea un nuevo proceso
func NewProcess(label string, burst, arrival, queueID, priority int) *Process {
    return &Process{
        Label:     label,
        BurstTime: burst,
        Arrival:   arrival,
        QueueID:   queueID,
        Priority:  priority,
        Remaining: burst,
    }
}

// String retorna representación del proceso
func (p *Process) String() string {
    return fmt.Sprintf("%s;%d;%d;%d;%d;%d;%d;%d;%d",
        p.Label, p.BurstTime, p.Arrival, p.QueueID, p.Priority,
        p.WaitingTime, p.FinishTime, p.ResponseTime, p.TurnaroundTime)
}

// CalculateMetrics calcula las métricas finales del proceso
func (p *Process) CalculateMetrics() {
    p.TurnaroundTime = p.FinishTime - p.Arrival
    p.WaitingTime = p.TurnaroundTime - p.BurstTime
    if p.StartTime != nil {
        p.ResponseTime = *p.StartTime - p.Arrival
    }
}
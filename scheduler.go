package main

import (
    "fmt"
    "sort"
)

type Scheduler struct {
    Time       int
    Queue1     *RoundRobinQueue
    Queue2     *RoundRobinQueue
    Queue3     *SJFQueue
    Processes  []*Process
    Completed  []*Process
    Current    *Process
    CurrentQ   int
    Added      map[string]bool
}

func NewScheduler() *Scheduler {
    return &Scheduler{
        Time:      0,
        Queue1:    NewRoundRobinQueue(1),
        Queue2:    NewRoundRobinQueue(3),
        Queue3:    NewSJFQueue(),
        Processes: make([]*Process, 0),
        Completed: make([]*Process, 0),
        Added:     make(map[string]bool),
    }
}

func (s *Scheduler) AddProcess(p *Process) {
    s.Processes = append(s.Processes, p)
}

// CheckArrivals verifica si hay procesos que llegaron en el tiempo actual
func (s *Scheduler) CheckArrivals() {
    for _, p := range s.Processes {
        // Solo agregar si el proceso ha llegado y no ha sido agregado antes
        if p.Arrival <= s.Time && !s.Added[p.Label] {
            s.Added[p.Label] = true
            switch p.QueueID {
            case 1:
                s.Queue1.Add(p)
            case 2:
                s.Queue2.Add(p)
            case 3:
                s.Queue3.Add(p)
            }
            fmt.Printf("[T=%d] Proceso %s llegó a Cola %d\n", s.Time, p.Label, p.QueueID)
        }
    }
}

// GetNextProcess obtiene el siguiente proceso según prioridad de colas
func (s *Scheduler) GetNextProcess() *Process {
    // Prioridad: Cola1 > Cola2 > Cola3
    if s.Queue1.HasPending() {
        s.CurrentQ = 1
        return s.Queue1.Next(s.Time)
    }
    if s.Queue2.HasPending() {
        s.CurrentQ = 2
        return s.Queue2.Next(s.Time)
    }
    if s.Queue3.HasPending() {
        s.CurrentQ = 3
        return s.Queue3.Next(s.Time)
    }
    s.CurrentQ = 0
    return nil
}

// Run ejecuta la simulación
func (s *Scheduler) Run() {
    fmt.Println("=== Iniciando Simulación MLQ ===")
    fmt.Println("Esquema: Cola1=RR(1), Cola2=RR(3), Cola3=SJF")
    fmt.Println()

    // Límite de seguridad para evitar bucles infinitos
    maxTime := 100000
    
    for len(s.Completed) < len(s.Processes) && s.Time < maxTime {
        s.CheckArrivals()
        
        if s.Current == nil {
            s.Current = s.GetNextProcess()
        }

        if s.Current == nil {
            s.Time++
            continue
        }

        // Registrar tiempo de inicio
        if s.Current.StartTime == nil {
            startTime := s.Time
            s.Current.StartTime = &startTime
            fmt.Printf("[T=%d] Proceso %s INICIA (Cola %d)\n", s.Time, s.Current.Label, s.CurrentQ)
        }

        // Ejecutar 1 unidad de tiempo
        s.Current.Remaining--
        fmt.Printf("[T=%d] Ejecutando %s (Remaining=%d, Cola=%d)\n", 
            s.Time, s.Current.Label, s.Current.Remaining, s.CurrentQ)

        // Decrementar quantum de las colas RR
        if s.CurrentQ == 1 {
            s.Queue1.DecrementQuantum()
        } else if s.CurrentQ == 2 {
            s.Queue2.DecrementQuantum()
        }

        s.Time++

        // Verificar si el proceso terminó
        if s.Current.Remaining == 0 {
            s.Current.FinishTime = s.Time
            s.Current.CalculateMetrics()
            s.Completed = append(s.Completed, s.Current)
            fmt.Printf("[T=%d] Proceso %s COMPLETADO (WT=%d, TAT=%d, RT=%d)\n",
                s.Time, s.Current.Label, s.Current.WaitingTime, 
                s.Current.TurnaroundTime, s.Current.ResponseTime)
            
            if s.CurrentQ == 1 {
                s.Queue1.RequeueIfNeeded()
            } else if s.CurrentQ == 2 {
                s.Queue2.RequeueIfNeeded()
            } else if s.CurrentQ == 3 {
                s.Queue3.CompleteProcess()
            }
            s.Current = nil
        } else {
            // Quantum agotado en RR
            if s.CurrentQ == 1 && s.Queue1.TimeLeft == 0 {
                fmt.Printf("[T=%d] Quantum agotado para %s en Cola 1\n", s.Time, s.Current.Label)
                s.Queue1.RequeueIfNeeded()
                s.Current = nil
            } else if s.CurrentQ == 2 && s.Queue2.TimeLeft == 0 {
                fmt.Printf("[T=%d] Quantum agotado para %s en Cola 2\n", s.Time, s.Current.Label)
                s.Queue2.RequeueIfNeeded()
                s.Current = nil
            }
            // Para SJF (Cola 3), continuar ejecutando hasta completar
        }
    }

    if s.Time >= maxTime {
        fmt.Println("\n⚠️ ADVERTENCIA: Se alcanzó el límite de tiempo máximo")
    }

    fmt.Println("\n=== Simulación Completada ===")
}

// GetAverages calcula los promedios
func (s *Scheduler) GetAverages() (float64, float64, float64, float64) {
    if len(s.Completed) == 0 {
        return 0, 0, 0, 0
    }
    
    var totalWT, totalCT, totalRT, totalTAT float64
    n := float64(len(s.Completed))

    for _, p := range s.Completed {
        totalWT += float64(p.WaitingTime)
        totalCT += float64(p.FinishTime)
        totalRT += float64(p.ResponseTime)
        totalTAT += float64(p.TurnaroundTime)
    }

    return totalWT / n, totalCT / n, totalRT / n, totalTAT / n
}

// SortCompleted ordena los procesos completados por label
func (s *Scheduler) SortCompleted() {
    sort.Slice(s.Completed, func(i, j int) bool {
        return s.Completed[i].Label < s.Completed[j].Label
    })
}
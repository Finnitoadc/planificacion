package main

import "sort"

// Queue interfaz para las diferentes políticas de planificación
type Queue interface {
    Add(p *Process)
    Next(currentTime int) *Process
    HasPending() bool
    GetAll() []*Process
}

// RoundRobinQueue implementa Round Robin
type RoundRobinQueue struct {
    Processes []*Process
    Quantum   int
    TimeLeft  int
    Current   *Process
}

func NewRoundRobinQueue(quantum int) *RoundRobinQueue {
    return &RoundRobinQueue{
        Processes: make([]*Process, 0),
        Quantum:   quantum,
        TimeLeft:  0,
    }
}

func (rr *RoundRobinQueue) Add(p *Process) {
    rr.Processes = append(rr.Processes, p)
}

func (rr *RoundRobinQueue) Next(currentTime int) *Process {
    if len(rr.Processes) == 0 {
        rr.Current = nil
        return nil
    }

    // Si no hay proceso actual o se acabó el quantum
    if rr.Current == nil || rr.TimeLeft == 0 {
        // Tomar el siguiente proceso de la cola
        rr.Current = rr.Processes[0]
        rr.Processes = rr.Processes[1:]
        rr.TimeLeft = rr.Quantum
    }

    return rr.Current
}

func (rr *RoundRobinQueue) RequeueIfNeeded() {
    if rr.Current != nil && rr.Current.Remaining > 0 {
        rr.Processes = append(rr.Processes, rr.Current)
    }
    rr.Current = nil
    rr.TimeLeft = 0
}

func (rr *RoundRobinQueue) DecrementQuantum() {
    if rr.TimeLeft > 0 {
        rr.TimeLeft--
    }
}

func (rr *RoundRobinQueue) HasPending() bool {
    return len(rr.Processes) > 0 || rr.Current != nil
}

func (rr *RoundRobinQueue) GetAll() []*Process {
    all := make([]*Process, len(rr.Processes))
    copy(all, rr.Processes)
    if rr.Current != nil {
        all = append(all, rr.Current)
    }
    return all
}

// SJFQueue implementa Shortest Job First (no expropiativo)
type SJFQueue struct {
    Processes []*Process
    Current   *Process
}

func NewSJFQueue() *SJFQueue {
    return &SJFQueue{
        Processes: make([]*Process, 0),
    }
}

func (sjf *SJFQueue) Add(p *Process) {
    sjf.Processes = append(sjf.Processes, p)
    // Ordenar por tiempo restante (SJF)
    sort.Slice(sjf.Processes, func(i, j int) bool {
        if sjf.Processes[i].Remaining == sjf.Processes[j].Remaining {
            return sjf.Processes[i].Priority > sjf.Processes[j].Priority
        }
        return sjf.Processes[i].Remaining < sjf.Processes[j].Remaining
    })
}

func (sjf *SJFQueue) Next(currentTime int) *Process {
    // SJF es no expropiativo, ejecuta hasta completar
    if sjf.Current == nil && len(sjf.Processes) > 0 {
        sjf.Current = sjf.Processes[0]
        sjf.Processes = sjf.Processes[1:]
    }
    return sjf.Current
}

func (sjf *SJFQueue) CompleteProcess() {
    sjf.Current = nil
}

func (sjf *SJFQueue) HasPending() bool {
    return len(sjf.Processes) > 0 || sjf.Current != nil
}

func (sjf *SJFQueue) GetAll() []*Process {
    all := make([]*Process, len(sjf.Processes))
    copy(all, sjf.Processes)
    if sjf.Current != nil {
        all = append(all, sjf.Current)
    }
    return all
}
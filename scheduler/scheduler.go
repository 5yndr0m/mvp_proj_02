package scheduler

import (
	"log"
	"sync"
	"time"

	"github.com/syetalabs/CMS-Backend/services"
)

// Scheduler handles background tasks for session automation
type Scheduler struct {
	sessionService *services.SessionAutomationService
	ticker         *time.Ticker
	done           chan bool
	running        sync.Mutex // prevents overlapping automation cycles
}

// NewScheduler creates a new scheduler instance
func NewScheduler() (*Scheduler, error) {
	sessionService, err := services.NewSessionAutomationService()
	if err != nil {
		return nil, err
	}

	return &Scheduler{
		sessionService: sessionService,
		ticker:         time.NewTicker(1 * time.Hour), // Check every hour
		done:           make(chan bool),
	}, nil
}

// Start begins the scheduler with 1-minute intervals
func (s *Scheduler) Start() {
	log.Println("Starting session automation scheduler...")

	// Run immediately once
	go s.runTasks()

	// Then run every minute
	s.ticker = time.NewTicker(1 * time.Minute)

	go func() {
		for {
			select {
			case <-s.ticker.C:
				go s.runTasks()
			case <-s.done:
				log.Println("Stopping session automation scheduler...")
				return
			}
		}
	}()

	log.Println("Session automation scheduler started successfully")
}

// Stop stops the scheduler
func (s *Scheduler) Stop() {
	if s.ticker != nil {
		s.ticker.Stop()
	}
	s.done <- true
}

// runTasks executes the automation cycle.
// The mutex ensures only one cycle runs at a time — if the previous cycle
// is still running when the ticker fires, the new invocation returns immediately.
func (s *Scheduler) runTasks() {
	if !s.running.TryLock() {
		log.Println("Session automation: previous cycle still running, skipping this tick")
		return
	}
	defer s.running.Unlock()

	defer func() {
		if r := recover(); r != nil {
			log.Printf("Scheduler task panicked: %v", r)
		}
	}()

	// Run session automation every minute
	err := s.sessionService.RunAutomationCycle()
	if err != nil {
		log.Printf("Session automation cycle error: %v", err)
	}
}

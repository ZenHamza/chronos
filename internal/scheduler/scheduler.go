package scheduler

import (
	"sync"
	"time"

	"github.com/ZenHamza/chronos/internal/types"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/robfig/cron/v3"
	"github.com/rs/zerolog"
)

type JobFunc func()

type Scheduler struct {
	cron     *cron.Cron
	redis    *redis.Client
	jobs     map[string]cron.EntryID
	funcs    map[string]JobFunc
	mu       sync.RWMutex
	logger   *zerolog.Logger
	jobStore []types.Job
}

func New(redisAddr string, logger *zerolog.Logger) *Scheduler {
	rdb := redis.NewClient(&redis.Options{Addr: redisAddr})
	return &Scheduler{
		cron:     cron.New(cron.WithSeconds()),
		redis:    rdb,
		jobs:     make(map[string]cron.EntryID),
		funcs:    make(map[string]JobFunc),
		logger:   logger,
		jobStore: []types.Job{},
	}
}

func (s *Scheduler) Start() {
	s.cron.Start()
	s.logger.Info().Msg("Scheduler started")
}

func (s *Scheduler) Stop() {
	ctx := s.cron.Stop()
	<-ctx.Done()
	s.logger.Info().Msg("Scheduler stopped")
}

func (s *Scheduler) AddJob(schedule, name string, fn JobFunc) (string, error) {
	id := uuid.New().String()
	entryID, err := s.cron.AddFunc(schedule, fn)
	if err != nil {
		return "", err
	}
	s.mu.Lock()
	s.jobs[name] = entryID
	s.funcs[name] = fn
	s.jobStore = append(s.jobStore, types.Job{
		ID:       id,
		Name:     name,
		Schedule: schedule,
		Enabled:  true,
		Created:  time.Now(),
	})
	s.mu.Unlock()
	s.logger.Info().Str("job", name).Str("schedule", schedule).Msg("Job added")
	return id, nil
}

func (s *Scheduler) RemoveJob(name string) {
	s.mu.Lock()
	if entryID, ok := s.jobs[name]; ok {
		s.cron.Remove(entryID)
		delete(s.jobs, name)
		delete(s.funcs, name)
	}
	s.mu.Unlock()
	s.logger.Info().Str("job", name).Msg("Job removed")
}

func (s *Scheduler) ListJobs() []types.Job {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]types.Job, len(s.jobStore))
	copy(result, s.jobStore)
	return result
}

func (s *Scheduler) GetJob(name string) *types.Job {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, j := range s.jobStore {
		if j.Name == name {
			return &j
		}
	}
	return nil
}

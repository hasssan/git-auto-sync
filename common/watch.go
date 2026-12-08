package common

import (
	"log"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/rjeczalik/notify"
	"github.com/ztrue/tracerr"
	git "gopkg.in/src-d/go-git.v4"
)

// FIXME: Replace the logger with returning an error and retrying after 'x' minutes

type RepoConfig struct {
	RepoPath     string
	PollInterval time.Duration
	FSLag        time.Duration
	GitExec      string
	Env          []string
}

type AwakeNotifier interface {
	Start(chan bool) error
}

func NewRepoConfig(repoPath string) (RepoConfig, error) {
	repo, err := git.PlainOpen(repoPath)
	if err != nil {
		return RepoConfig{}, tracerr.Wrap(err)
	}

	config, err := repo.Config()
	if err != nil {
		return RepoConfig{}, tracerr.Wrap(err)
	}

	autoSyncSection := config.Raw.Section("auto-sync")

	pollInterval := 10 * time.Minute
	if autoSyncSection.Option("syncInterval") != "" {
		secondsStr := autoSyncSection.Option("syncInterval")
		seconds, err := strconv.Atoi(secondsStr)
		if err != nil {
			return RepoConfig{}, tracerr.Wrap(err)
		}

		pollInterval = time.Duration(seconds) * time.Second
	}

	gitExec := ""
	if autoSyncSection.Option("exec") != "" {
		gitExec = autoSyncSection.Option("exec")

		_, err := os.Stat(gitExec)
		if err != nil {
			return RepoConfig{}, tracerr.Wrap(err)
		}
	}

	return RepoConfig{
		RepoPath:     repoPath,
		PollInterval: pollInterval,
		FSLag:        1 * time.Second,
		GitExec:      gitExec,
	}, nil
}

func WatchForChanges(cfg RepoConfig) error {
	repoPath := cfg.RepoPath

	err := AutoSync(cfg)
	if err != nil {
		log.Printf("initial sync failed for %s: %v", repoPath, err)
	}

	notifyFilteredChannel := make(chan bool, 100)
	pollTicker := time.NewTicker(cfg.PollInterval)
	defer pollTicker.Stop()

	// Filtered events
	go func() {
		notifier, err := NewAwakeNotifier()
		if err != nil {
			log.Printf("unable to create awake notifier for %s: %v", repoPath, err)
			return
		}

		err = notifier.Start(notifyFilteredChannel)
		if err != nil {
			log.Printf("unable to start awake notifier for %s: %v", repoPath, err)
			return
		}

		for {
			select {
			case <-notifyFilteredChannel:
				time.Sleep(cfg.FSLag)

				err := AutoSync(cfg)
				if err != nil {
					log.Printf("sync failed for %s: %v", repoPath, err)
				}
				continue

			case <-pollTicker.C:
				err := AutoSync(cfg)
				if err != nil {
					log.Printf("sync failed for %s: %v", repoPath, err)
				}
			}
		}
	}()

	//
	// Watch for FS events
	//
	notifyChannel := make(chan notify.EventInfo, 100)

	err = notify.Watch(filepath.Join(repoPath, "..."), notifyChannel, notify.Write, notify.Rename, notify.Remove, notify.Create)
	if err != nil {
		return tracerr.Wrap(err)
	}
	defer notify.Stop(notifyChannel)

	for {
		ei := <-notifyChannel
		ignore, err := ShouldIgnoreFile(repoPath, ei.Path())
		if err != nil {
			return tracerr.Wrap(err)
		}
		if ignore {
			continue
		}

		select {
		case notifyFilteredChannel <- true:
		default:
			// A sync is already queued. Coalesce rapid filesystem events.
		}
	}
}

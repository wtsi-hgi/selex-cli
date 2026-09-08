package wr

import (
	"context"
	"fmt"
	"os/exec"
	"time"

	"github.com/VertebrateResequencing/wr/client"
	"github.com/VertebrateResequencing/wr/jobqueue"
	"github.com/inconshreveable/log15/v3"
)

type Wr struct {
	scheduler  client.Scheduler
	context    context.Context
	ctxCancel  context.CancelFunc
	jobOptions client.SubmitJobsOptions
	cwd        string
}

func New(timeout time.Duration, cwd string) (*Wr, error) {
	schedulerSettings := client.SchedulerSettings{
		Deployment:  "production",
		Timeout:     time.Minute * 5,
		Logger:      log15.New(),
		QueuesAvoid: "interactive,inference",
	}

	s, err := client.New(schedulerSettings)
	if err != nil {
		fmt.Println("Starting wr..")
		cmd := exec.Command("wr", "manager", "start")
		_, err := cmd.Output()
		if err != nil {
			return nil, fmt.Errorf("could not start manager: %w", err)
		}
		s, err = client.New(schedulerSettings)
		if err != nil {
			return nil, fmt.Errorf("error creating wr client: %w", err)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)

	return &Wr{
		scheduler:  *s,
		context:    ctx,
		ctxCancel:  cancel,
		jobOptions: client.SubmitJobsOptions{},
		cwd:        cwd,
	}, nil
}

func (w *Wr) Close() error {
	w.ctxCancel()
	err := w.scheduler.Disconnect()
	if err != nil {
		return err
	}
	return nil
}

func (w *Wr) SetJobRerun(rerun bool) {
	w.jobOptions.RerunCompleted = rerun
}

func (w *Wr) ExecuteAndWait(commands []string, id, group string, dep []string) error {
	jobs := w.createJobs(commands, id, group, dep)
	_, err := w.scheduler.SubmitJobsAndWait(w.context, jobs, w.jobOptions)
	if err != nil {
		return err
	}
	return err
}

func (w *Wr) Execute(commands []string, id, group string, dep []string) error {
	jobs := w.createJobs(commands, id, group, dep)
	_, err := w.scheduler.SubmitJobsAndReturnIDs(jobs, w.jobOptions)
	if err != nil {
		return err
	}
	return err
}

func (w *Wr) createJobs(commands []string, id, group string, dep []string) []*jobqueue.Job {
	var jobs []*jobqueue.Job
	requirements := client.DefaultRequirements()
	requirements.Cores = 2
	for _, cmd := range commands {
		j := w.scheduler.NewJob(cmd, group+"-"+id, group, group+"-"+id, "", requirements)
		j.CwdMatters = false
		j.Cwd = w.cwd
		j.Behaviours = append(j.Behaviours, &jobqueue.Behaviour{
			When: jobqueue.OnExit,
			Do:   jobqueue.CleanupAll,
			Arg:  nil,
		})

		var depends jobqueue.Dependencies
		for _, d := range dep {
			depends = append(depends, jobqueue.NewDepGroupDependency(d))
		}

		j.Dependencies = depends
		jobs = append(jobs, j)
	}
	return jobs
}

func (w *Wr) GetGroupStdout(id, group string) ([]string, error) {
	var outputs []string

	jobs, err := w.scheduler.FindJobsByRepGroupSuffix(group + "-" + id)
	if err != nil {
		return nil, err
	}

	for _, j := range jobs {
		out, err := j.StdOut()
		if err != nil {
			return nil, err
		}

		outputs = append(outputs, out)
	}

	return outputs, nil
}

package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/jmeekerdev/niriban/internal/collect/idle"
	"github.com/jmeekerdev/niriban/internal/config"
	"github.com/jmeekerdev/niriban/internal/doctor"
	"github.com/jmeekerdev/niriban/internal/store"
	"github.com/jmeekerdev/niriban/internal/wm/detect"
)

func runDoctor(args []string) error {
	flag.NewFlagSet("doctor", flag.ExitOnError).Parse(args)
	paths := config.DefaultPaths()
	cfg, err := config.Load(paths.ConfigFile())
	if err != nil {
		fmt.Printf("%-4s  %-18s %v\n", doctor.Fail, "config", err)
		cfg = config.Default()
	}
	comp, compErr := detect.Find(cfg.Compositor, os.Getenv)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	res := doctor.Run(ctx, doctor.Env{Paths: paths, Config: cfg, Compositor: comp, CompositorErr: compErr,
		WaylandSocket: idle.SocketPath(), Now: time.Now()})
	failed := false
	for _, r := range res {
		fmt.Printf("%-4s  %-18s %s\n", r.Level, r.Name, r.Detail)
		failed = failed || r.Level == doctor.Fail
	}
	if failed {
		return errors.New("some checks failed")
	}
	return nil
}

func runEvents(args []string) error {
	fs := flag.NewFlagSet("events", flag.ExitOnError)
	since := fs.Duration("since", time.Hour, "how far back to show")
	source := fs.String("source", "", "only this source")
	fs.Parse(args)

	st, err := store.Open(config.DefaultPaths().DBFile())
	if err != nil {
		return err
	}
	defer st.Close()
	now := time.Now()
	evs, err := st.Events(context.Background(), now.Add(-*since), now.Add(time.Minute))
	if err != nil {
		return err
	}
	for _, e := range evs {
		if *source != "" && e.Source != *source {
			continue
		}
		data, _ := json.Marshal(e.Data)
		fmt.Printf("%s %-7s %-14s uid=%-5d %s\n", e.TS.Format("15:04:05.000"), e.Source, e.Kind, e.UID, data)
	}
	return nil
}

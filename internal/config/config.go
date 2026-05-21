package config

import (
    "os"
    
    "gopkg.in/yaml.v3"
)

type Config struct {
    Pool struct {
        InitialWorkers int `yaml:"initial_workers"`
        MinWorkers     int `yaml:"min_workers"`
        MaxWorkers     int `yaml:"max_workers"`
        QueueSize      int `yaml:"queue_size"`
    } `yaml:"pool"`
    
    Controller struct {
        Type string `yaml:"type"`
        PID  struct {
            TargetLatencyMs int     `yaml:"target_latency_ms"`
            Kp              float64 `yaml:"kp"`
            Ki              float64 `yaml:"ki"`
            Kd              float64 `yaml:"kd"`
        } `yaml:"pid"`
        Rule struct {
            UpperThresholdMs int `yaml:"upper_threshold_ms"`
            LowerThresholdMs int `yaml:"lower_threshold_ms"`
        } `yaml:"rule"`
    } `yaml:"controller"`
    
    Tuner struct {
        IntervalMs int `yaml:"interval_ms"`
    } `yaml:"tuner"`
    
    Server struct {
        Port int `yaml:"port"`
    } `yaml:"server"`
}

func Load(path string) (*Config, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        return nil, err
    }
    
    cfg := &Config{}
    cfg.Pool.InitialWorkers = 2
    cfg.Pool.MinWorkers = 2
    cfg.Pool.MaxWorkers = 50
    cfg.Pool.QueueSize = 2000
    cfg.Server.Port = 8080
    cfg.Tuner.IntervalMs = 500
    
    if err := yaml.Unmarshal(data, cfg); err != nil {
        return nil, err
    }
    
    return cfg, nil
}
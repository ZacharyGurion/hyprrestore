package rules

import (
  "strings"

  "hyprsession/internal/config"
)

type Engine struct {
  rules []config.RestoreRule
}

func NewEngine(rules []config.RestoreRule) *Engine {
  return &Engine{rules: rules}
}

func (e *Engine) Match(class, title string) string {
  for _, rule := range e.rules {
    if matchRule(rule.Match, class, title) {
      return rule.Method
    }
  }
  return "relaunch" // default
}

func matchRule(pattern, class, title string) bool {
  // Simple pattern matching
  // Supports: class:firefox, title:Claude, class:*
  parts := strings.SplitN(pattern, ":", 2)
  if len(parts) != 2 {
    return false
  }

  matchType := parts[0]
  matchValue := parts[1]

  switch matchType {
  case "class":
    if matchValue == "*" {
      return true
    }
    return strings.Contains(class, matchValue)
  case "title":
    return strings.Contains(title, matchValue)
  }

  return false
}

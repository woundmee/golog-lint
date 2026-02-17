package main

import (
	"github.com/woundmee/golog-lint/pkg/analyzer"
	"golang.org/x/tools/go/analysis"
)

// для golangci-lint
type analyzerPlugin struct{}

func (p *analyzerPlugin) GetAnalyzers() []*analysis.Analyzer {
	return []*analysis.Analyzer{
		analyzer.Analyzer,
	}
}

var AnalyzerPlugin analyzerPlugin

//ff:func feature=cli type=command control=sequence
//ff:what context 서브커맨드 — LLM 기반 4단계 컨텍스트 탐색
package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	ffcontext "github.com/park-jun-woo/filefunc/internal/context"
	"github.com/park-jun-woo/filefunc/internal/parse"
	"github.com/park-jun-woo/filefunc/internal/walk"
	"github.com/spf13/cobra"
)

var contextCmd = &cobra.Command{
	Use:   "context <prompt>",
	Short: "Find relevant code context using LLM scoring",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		prompt := args[0]
		root, _ := cmd.Flags().GetString("root")
		langFlag, _ := cmd.Flags().GetString("lang")
		depth, _ := cmd.Flags().GetInt("depth")
		whatRate, _ := cmd.Flags().GetFloat64("what-rate")
		bodyRate, _ := cmd.Flags().GetFloat64("body-rate")
		modelName, _ := cmd.Flags().GetString("model")
		endpoint, _ := cmd.Flags().GetString("endpoint")
		search, _ := cmd.Flags().GetString("search")

		lang, err := ResolveLang(langFlag, root)
		if err != nil {
			return err
		}

		if err := CheckProjectRootForLang(root, lang); err != nil {
			return err
		}

		cb, err := parse.ParseCodebook(filepath.Join(root, "codebook.yaml"))
		if err != nil {
			return fmt.Errorf("codebook.yaml not found: %w", err)
		}

		ignorePatterns := walk.ParseFFIgnore(filepath.Join(root, ".ffignore"))
		files, err := LoadFilesForLang(root, lang, ignorePatterns)
		if err != nil {
			return err
		}

		generate := func(p string) (string, error) {
			return ollamaGenerate(endpoint, modelName, p)
		}

		return ffcontext.RunPipeline(os.Stdout, files, ffcontext.PipelineConfig{
			Prompt:   prompt,
			Search:   search,
			Depth:    depth,
			WhatRate: whatRate,
			BodyRate: bodyRate,
			Codebook: cb,
			Generate: generate,
		})
	},
}

func ollamaGenerate(endpoint, model, prompt string) (string, error) {
	reqBody, err := json.Marshal(map[string]interface{}{
		"model": model, "prompt": prompt, "stream": false,
		"options": map[string]interface{}{"temperature": 0, "num_predict": 200},
	})
	if err != nil {
		return "", fmt.Errorf("marshal request: %w", err)
	}
	resp, err := http.Post(endpoint+"/api/generate", "application/json", bytes.NewReader(reqBody))
	if err != nil {
		return "", fmt.Errorf("ollama not available at %s", endpoint)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("ollama returned %d: %s", resp.StatusCode, string(body))
	}
	var result struct{ Response string }
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("unmarshal response: %w", err)
	}
	return result.Response, nil
}

func init() {
	contextCmd.Flags().String("root", ".", "project root")
	contextCmd.Flags().Int("depth", 4, "pipeline depth (1-4)")
	contextCmd.Flags().Float64("what-rate", 0.2, "what scoring threshold")
	contextCmd.Flags().Float64("body-rate", 0.5, "body scoring threshold")
	contextCmd.Flags().String("model", "gpt-oss:20b", "ollama model name")
	contextCmd.Flags().String("endpoint", "http://localhost:11434", "ollama endpoint")
	contextCmd.Flags().String("search", "", "direct annotation filter (e.g. \"feature=validate type=rule\")")
	contextCmd.Flags().String("lang", "", "language (go, python, typescript, csharp, java, or rust; auto-detect if omitted)")
	rootCmd.AddCommand(contextCmd)
}

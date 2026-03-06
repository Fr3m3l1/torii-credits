package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

var httpClient = &http.Client{Timeout: 15 * time.Second}

type Request struct {
	Action string `json:"action"`
	Input  string `json:"input"`
	ChatID string `json:"chat_id"`
	UserID string `json:"user_id"`
}

type Response struct {
	Output string `json:"output"`
	Error  string `json:"error"`
}

type Params struct {
	Threshold  *float64 `json:"threshold"`   // warn when limit_remaining < threshold (prepaid) or usage > threshold (pay-as-you-go)
	SetDefault bool     `json:"set_default"` // if true, persist threshold as env default (informational only)
}

type keyInfo struct {
	Label          string   `json:"label"`
	Usage          float64  `json:"usage"`
	UsageDaily     float64  `json:"usage_daily"`
	UsageWeekly    float64  `json:"usage_weekly"`
	UsageMonthly   float64  `json:"usage_monthly"`
	Limit          *float64 `json:"limit"`
	LimitRemaining *float64 `json:"limit_remaining"`
	IsFreeTier     bool     `json:"is_free_tier"`
}

type keyResponse struct {
	Data *keyInfo `json:"data"`
	Error *struct {
		Message string `json:"message"`
		Code    int    `json:"code"`
	} `json:"error"`
}

func fetchKeyInfo(apiKey string) (*keyInfo, error) {
	req, err := http.NewRequest("GET", "https://openrouter.ai/api/v1/auth/key", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %v", err)
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(resp.Body)
	var kr keyResponse
	if err := json.Unmarshal(raw, &kr); err != nil {
		return nil, fmt.Errorf("decode response: %v", err)
	}
	if kr.Error != nil {
		return nil, fmt.Errorf("API error %d: %s", kr.Error.Code, kr.Error.Message)
	}
	if kr.Data == nil {
		return nil, fmt.Errorf("empty response from API")
	}
	return kr.Data, nil
}

func respond(r Response) {
	json.NewEncoder(os.Stdout).Encode(r) //nolint
}

func formatCredits(amount float64) string {
	return fmt.Sprintf("$%.4f", amount)
}

func buildReport(info *keyInfo, threshold *float64) string {
	var sb strings.Builder

	// Header
	sb.WriteString("💳 OpenRouter Credit Report\n")
	sb.WriteString(strings.Repeat("─", 32) + "\n\n")

	// Account type
	if info.IsFreeTier {
		sb.WriteString("Account: Free tier\n")
	} else if info.Limit != nil {
		sb.WriteString(fmt.Sprintf("Account: Prepaid (limit: %s)\n", formatCredits(*info.Limit)))
	} else {
		sb.WriteString("Account: Pay-as-you-go (no spending limit)\n")
	}

	// Balance / remaining
	if info.LimitRemaining != nil {
		sb.WriteString(fmt.Sprintf("Balance remaining: %s\n", formatCredits(*info.LimitRemaining)))
	}

	// Usage breakdown
	sb.WriteString("\nUsage:\n")
	sb.WriteString(fmt.Sprintf("  Today:    %s\n", formatCredits(info.UsageDaily)))
	sb.WriteString(fmt.Sprintf("  Week:     %s\n", formatCredits(info.UsageWeekly)))
	sb.WriteString(fmt.Sprintf("  Month:    %s\n", formatCredits(info.UsageMonthly)))
	sb.WriteString(fmt.Sprintf("  All-time: %s\n", formatCredits(info.Usage)))

	// Threshold check
	if threshold != nil {
		sb.WriteString(fmt.Sprintf("\nAlert threshold: %s\n", formatCredits(*threshold)))

		if info.LimitRemaining != nil {
			// Prepaid account: warn when remaining < threshold
			if *info.LimitRemaining < *threshold {
				sb.WriteString(fmt.Sprintf("\n⚠️  WARNING: Balance remaining (%s) is below your threshold (%s). Top up soon!\n",
					formatCredits(*info.LimitRemaining), formatCredits(*threshold)))
			} else {
				sb.WriteString(fmt.Sprintf("\n✅ Balance OK (%s remaining, threshold %s)\n",
					formatCredits(*info.LimitRemaining), formatCredits(*threshold)))
			}
		} else {
			// Pay-as-you-go: warn when total usage > threshold (useful as a spending guard)
			if info.Usage > *threshold {
				sb.WriteString(fmt.Sprintf("\n⚠️  WARNING: Total spend (%s) has exceeded your threshold (%s).\n",
					formatCredits(info.Usage), formatCredits(*threshold)))
			} else {
				remaining := *threshold - info.Usage
				sb.WriteString(fmt.Sprintf("\n✅ Spend OK (used %s of %s threshold, %s remaining headroom)\n",
					formatCredits(info.Usage), formatCredits(*threshold), formatCredits(remaining)))
			}
		}
	} else {
		// No threshold set — prompt user
		sb.WriteString("\nNo alert threshold set. To receive warnings, call:\n")
		sb.WriteString("  credits(threshold=5.0)\n")
		sb.WriteString("Or set TORII_CREDITS_THRESHOLD in config.yaml extensions.env.\n")
	}

	return sb.String()
}

func main() {
	var req Request
	if err := json.NewDecoder(os.Stdin).Decode(&req); err != nil {
		respond(Response{Error: "decode request: " + err.Error()})
		return
	}

	var p Params
	if req.Input != "" && req.Input != "null" && req.Input != "{}" {
		if err := json.Unmarshal([]byte(req.Input), &p); err != nil {
			respond(Response{Error: "invalid params: " + err.Error()})
			return
		}
	}

	apiKey := os.Getenv("TORII_OPENROUTER_API_KEY")
	if apiKey == "" {
		respond(Response{Error: "TORII_OPENROUTER_API_KEY not set"})
		return
	}

	// Resolve threshold: explicit param > env var > nil
	threshold := p.Threshold
	if threshold == nil {
		if envVal := os.Getenv("TORII_CREDITS_THRESHOLD"); envVal != "" {
			if v, err := strconv.ParseFloat(envVal, 64); err == nil {
				threshold = &v
			}
		}
	}

	info, err := fetchKeyInfo(apiKey)
	if err != nil {
		respond(Response{Error: "fetch key info: " + err.Error()})
		return
	}

	report := buildReport(info, threshold)
	respond(Response{Output: report})
}

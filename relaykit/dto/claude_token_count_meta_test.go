package dto

import (
	"testing"

	kitutil "github.com/QuantumNous/new-api/relaykit/relayconvert/kitutil"
	"github.com/QuantumNous/new-api/relaykit/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClaudeRequestGetTokenCountMetaToolResult(t *testing.T) {
	const toolOutput = "package main\n\nfunc main() {\n\tprintln(\"hi\")\n}"
	const imageData = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg=="
	const pdfData = "JVBERi0xLjQKJeLjz9MK"

	tests := []struct {
		name           string
		raw            string
		wantContains   []string
		wantNotContain []string
		wantFileTypes  []types.FileType
	}{
		{
			name: "string tool_result counted as raw text without JSON escaping",
			raw: `{"model":"claude-opus-4-5","max_tokens":1,"messages":[
				{"role":"user","content":[{"type":"tool_result","tool_use_id":"c1","content":"package main\n\nfunc main() {\n\tprintln(\"hi\")\n}"}]}
			]}`,
			wantContains:   []string{toolOutput},
			wantNotContain: []string{`\n`},
		},
		{
			name: "array tool_result separates text and base64 image into Files",
			raw: `{"model":"claude-opus-4-5","max_tokens":1,"messages":[
				{"role":"user","content":[{"type":"tool_result","tool_use_id":"c2","content":[
					{"type":"text","text":"screenshot taken"},
					{"type":"image","source":{"type":"base64","media_type":"image/png","data":"` + imageData + `"}}
				]}]}
			]}`,
			wantContains:   []string{"screenshot taken"},
			wantNotContain: []string{imageData},
			wantFileTypes:  []types.FileType{types.FileTypeImage},
		},
		{
			name: "array tool_result routes non-image file source as FileTypeFile",
			raw: `{"model":"claude-opus-4-5","max_tokens":1,"messages":[
				{"role":"user","content":[{"type":"tool_result","tool_use_id":"c3","content":[
					{"type":"document","source":{"type":"base64","media_type":"application/pdf","data":"` + pdfData + `"}}
				]}]}
			]}`,
			wantNotContain: []string{pdfData},
			wantFileTypes:  []types.FileType{types.FileTypeFile},
		},
		{
			name: "array tool_result falls back to marshaling unknown block types",
			raw: `{"model":"claude-opus-4-5","max_tokens":1,"messages":[
				{"role":"user","content":[{"type":"tool_result","tool_use_id":"c4","content":[
					{"type":"tool_reference","name":"read_file"}
				]}]}
			]}`,
			wantContains: []string{`"type":"tool_reference"`, `"name":"read_file"`},
		},
		{
			name: "nil tool_result content is ignored safely",
			raw: `{"model":"claude-opus-4-5","max_tokens":1,"messages":[
				{"role":"user","content":[{"type":"tool_result","tool_use_id":"c5"}]}
			]}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var req ClaudeRequest
			require.NoError(t, kitutil.Unmarshal([]byte(tt.raw), &req))

			meta := req.GetTokenCountMeta()
			require.NotNil(t, meta)

			for _, want := range tt.wantContains {
				assert.Contains(t, meta.CombineText, want)
			}
			for _, unwanted := range tt.wantNotContain {
				assert.NotContains(t, meta.CombineText, unwanted)
			}

			require.Len(t, meta.Files, len(tt.wantFileTypes))
			for i, wantType := range tt.wantFileTypes {
				assert.Equal(t, wantType, meta.Files[i].FileType)
				assert.NotNil(t, meta.Files[i].Source)
			}
		})
	}
}

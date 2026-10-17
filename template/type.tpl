{{/*gotype: github.com/alumigo/errors.Type */}}

{{define "en"}}
{{- "" -}}
    expected type '{{ type .Expected }}', actual '{{ type .Given }}'.
{{- "" -}}
{{end}}

{{define "ja"}}
{{- "" -}}
    {{- /* machine translated */ -}}
    期待値 '{{ type .Expected }}'、実際値 '{{ type .Given }}'.
{{- "" -}}
{{end}}

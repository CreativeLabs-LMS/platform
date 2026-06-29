{{/*
Expand image reference: registry/repository:tag
*/}}
{{- define "maths-platform.image" -}}
{{- $registry := .root.Values.imageRegistry | default "" -}}
{{- $repo := .repository -}}
{{- $tag := .root.Values.imageTag | default "latest" -}}
{{- if $registry -}}
{{- printf "%s/%s:%s" $registry $repo $tag -}}
{{- else -}}
{{- printf "%s:%s" $repo $tag -}}
{{- end -}}
{{- end }}

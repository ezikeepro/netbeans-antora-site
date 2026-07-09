{{- define "webcam-crm.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{- define "webcam-crm.fullname" -}}
{{- printf "%s-%s" .Release.Name (include "webcam-crm.name" .) | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{- define "webcam-crm.labels" -}}
app.kubernetes.io/name: {{ include "webcam-crm.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
helm.sh/chart: {{ .Chart.Name }}-{{ .Chart.Version }}
{{- end -}}

{{- define "webcam-crm.image" -}}
{{- $reg := .root.Values.image.registry -}}
{{- printf "%s/%s:%s" $reg .repo .tag -}}
{{- end -}}

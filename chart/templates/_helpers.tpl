{{/*
Names, labels and checked settings shared by the gavel chart's templates.
*/}}

{{- define "gavel.name" -}}
{{- .Chart.Name | trunc 63 | trimSuffix "-" }}
{{- end }}

{{- define "gavel.fullname" -}}
{{- if contains .Chart.Name .Release.Name }}
{{- .Release.Name | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- printf "%s-%s" .Release.Name .Chart.Name | trunc 63 | trimSuffix "-" }}
{{- end }}
{{- end }}

{{- define "gavel.labels" -}}
helm.sh/chart: {{ printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" }}
{{ include "gavel.selectorLabels" . }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{/* gavel serve's default --serve-pod-selector matches app.kubernetes.io/name=gavel. */}}
{{- define "gavel.selectorLabels" -}}
app.kubernetes.io/name: {{ include "gavel.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{- define "gavel.serviceAccountName" -}}
{{- if .Values.serviceAccount.create }}
{{- default (include "gavel.fullname" .) .Values.serviceAccount.name }}
{{- else }}
{{- default "default" .Values.serviceAccount.name }}
{{- end }}
{{- end }}

{{- define "gavel.postgresName" -}}
{{- printf "%s-postgresql" (include "gavel.fullname" .) | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/* The Secret holding the rendered ~/.gavel.yaml. */}}
{{- define "gavel.configSecretName" -}}
{{- default (printf "%s-config" (include "gavel.fullname" .)) .Values.storage.existingSecret }}
{{- end }}

{{/*
How gavel reaches gavel-proxy, as JSON: the settings of SSH workspaces, or else of runs' caches, or
else of the workspace webhook, whichever is on first, and an empty object without any.
*/}}
{{- define "gavel.proxy" -}}
{{- if .Values.workspace.substrate.enabled }}
{{- toJson .Values.workspace.substrate }}
{{- else if .Values.sandbox.substrate.cache.enabled }}
{{- toJson .Values.sandbox.substrate.cache }}
{{- else if .Values.workspace.webhook.enabled }}
{{- toJson .Values.workspace.webhook }}
{{- else }}
{{- toJson dict }}
{{- end }}
{{- end }}

{{/* Fails the render when a hosted install lacks a setting it cannot start without. */}}
{{- define "gavel.validate" -}}
{{- $_ := required "publicURL is required: the origin users reach gavel at, such as https://gavel.example.com" .Values.publicURL }}
{{- $_ := required "clerk.issuer is required: the Clerk Frontend API URL" .Values.clerk.issuer }}
{{- $_ := required "clerk.publishableKey is required: the Clerk publishable key (pk_...)" .Values.clerk.publishableKey }}
{{- $_ := required "clerk.clientId is required: the public OAuth client ID gavel login uses" .Values.clerk.clientId }}
{{- if .Values.secret.create }}
{{- $_ := required "clerk.secretKey is required: the Clerk secret key (sk_...), or set secret.create=false and bring the Secret" .Values.clerk.secretKey }}
{{- end }}
{{- if .Values.githubApp.id }}
{{- $_ := required "githubApp.slug is required with githubApp.id: the App's URL name, as in github.com/apps/<slug>" .Values.githubApp.slug }}
{{- $_ := required "githubApp.privateKeySecretRef.name is required with githubApp.id: the Secret holding the App's private key PEM" .Values.githubApp.privateKeySecretRef.name }}
{{- end }}
{{- if .Values.sandbox.enabled }}
{{- $_ := required "sandbox.substrate.template is required with sandbox.enabled: the image template its environments are created from, registered with ate-env manifest template --rootfs-image" .Values.sandbox.substrate.template }}
{{- $_ := required "sandbox.substrate.gavelName is required with sandbox.enabled: the name substrate's credential provider knows this gavel by, e.g. beta" .Values.sandbox.substrate.gavelName }}
{{- $_ := required "sandbox.substrate.credentialProviderToken.secretName is required with sandbox.enabled: the Secret holding the token substrate's credential provider fetches model keys with" .Values.sandbox.substrate.credentialProviderToken.secretName }}
{{- end }}
{{- if and .Values.billing.enabled (not .Values.sandbox.enabled) }}
{{- fail "billing.enabled needs sandbox.enabled: plans count the minutes of runs in substrate's environments" }}
{{- end }}
{{- if and .Values.billing.enabled .Values.secret.create }}
{{- $_ := required (printf "billing.webhookSigningSecret is required with billing.enabled: the signing secret (whsec_...) of the Clerk webhook endpoint %s/api/billing/clerk/webhook, or set secret.create=false and bring the Secret" (trimSuffix "/" .Values.publicURL)) .Values.billing.webhookSigningSecret }}
{{- end }}
{{- if .Values.workspace.substrate.enabled }}
{{- $_ := required "workspace.substrate.secretName is required" .Values.workspace.substrate.secretName }}
{{- else if .Values.sandbox.substrate.cache.enabled }}
{{- $_ := required "sandbox.substrate.cache.proxyURL is required with sandbox.substrate.cache.enabled: gavel-proxy's control service, https://host" .Values.sandbox.substrate.cache.proxyURL }}
{{- $_ := required "sandbox.substrate.cache.secretName is required with sandbox.substrate.cache.enabled: the Secret holding signing.pem and service-token" .Values.sandbox.substrate.cache.secretName }}
{{- else if .Values.workspace.webhook.enabled }}
{{- $_ := required "workspace.webhook.secretName is required with workspace.webhook.enabled: the Secret holding signing.pem" .Values.workspace.webhook.secretName }}
{{- end }}
{{- if and .Values.sandbox.substrate.cache.enabled (not .Values.sandbox.enabled) }}
{{- fail "sandbox.substrate.cache.enabled needs sandbox.enabled: the caches are mounted in runs' substrate environments" }}
{{- end }}
{{- if .Values.workspace.webhook.enabled }}
{{- $_ := required "workspace.webhook.prepareImage is required with workspace.webhook.enabled: the runner image opt-in pods' gavel-prepare runs" .Values.workspace.webhook.prepareImage }}
{{- end }}
{{- if .Values.sandbox.telltale.enabled }}
{{- if not .Values.sandbox.enabled }}
{{- fail "sandbox.telltale.enabled needs sandbox.enabled: runs reach telltale from substrate's environments" }}
{{- end }}
{{- $_ := required "sandbox.telltale.proxyURL is required with sandbox.telltale.enabled: telltale's proxy, http:// or https://host:port" .Values.sandbox.telltale.proxyURL }}
{{- $_ := required "sandbox.telltale.caCert is required with sandbox.telltale.enabled: telltale's MITM CA certificate, PEM" .Values.sandbox.telltale.caCert }}
{{- $_ := required "sandbox.telltale.signingKey.secretName is required with sandbox.telltale.enabled: the Secret with the key runs' JWTs are signed with" .Values.sandbox.telltale.signingKey.secretName }}
{{- if not .Values.sandbox.telltale.env }}
{{- fail "sandbox.telltale.env is required with sandbox.telltale.enabled: the variables runs' clients read, each set to its telltale placeholder" }}
{{- end }}
{{- end }}
{{- if and (eq .Values.storage.type "gcs") (not .Values.storage.existingSecret) }}
{{- $_ := required "storage.gcs.credentials is required for gcs storage: the service-account key JSON" .Values.storage.gcs.credentials }}
{{- end }}
{{- if and (has .Values.storage.type (list "s3" "gcs")) (not .Values.storage.existingSecret) }}
{{- $_ := required (printf "storage.bucket is required for %s storage" .Values.storage.type) .Values.storage.bucket }}
{{- end }}
{{- if not (has .Values.storage.type (list "local" "s3" "gcs")) }}
{{- fail (printf "storage.type must be local, s3 or gcs, got %q" .Values.storage.type) }}
{{- end }}
{{- end }}

{{/* The Secret holding CLERK_SECRET_KEY, GAVEL_SECRET_KEY and, with billing, CLERK_WEBHOOK_SIGNING_SECRET. */}}
{{- define "gavel.secretName" -}}
{{- default (include "gavel.fullname" .) .Values.secret.name }}
{{- end }}

{{/* The workspace webhook's Service, MutatingWebhookConfiguration and RBAC. */}}
{{- define "gavel.workspaceWebhookName" -}}
{{- printf "%s-workspace-webhook" (include "gavel.fullname" . | trunc 45 | trimSuffix "-") }}
{{- end }}

{{/* The Secret gavel serve keeps the workspace webhook's CA and certificate in. */}}
{{- define "gavel.workspaceWebhookTLSName" -}}
{{- printf "%s-tls" (include "gavel.workspaceWebhookName" .) }}
{{- end }}

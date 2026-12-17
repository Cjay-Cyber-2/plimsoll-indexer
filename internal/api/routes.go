package api

import "net/http"

// route is one endpoint: where it is served and how it is documented.
//
// Registration and documentation live in the same table so the two cannot
// drift. Handler serves exactly these routes and the OpenAPI document is
// generated from exactly these routes (see GeneratedOpenAPI), so adding an
// endpoint without documenting it, or documenting one that is not served, is
// not possible.
type route struct {
	Method  string
	Pattern string
	// Doc is the operation's OpenAPI body in YAML: summary, operationId,
	// parameters, responses. It is indented under the path and method when the
	// document is generated.
	Doc    string
	Handle func(*Server, http.ResponseWriter, *http.Request)
}

// routes returns the API's endpoints in the order they are documented.
func routes() []route {
	return []route{
		{
			Method:  "GET",
			Pattern: "/healthz",
			Handle:  (*Server).health,
			Doc: `
summary: Health check and indexer sync status
operationId: healthCheck
responses:
  '200':
    description: Indexer is healthy and synced
    content:
      application/json:
        schema:
          type: object
          properties:
            status:
              type: string
              example: "ok"
            ingested_to_ledger:
              type: integer
              example: 42
          required:
            - status
            - ingested_to_ledger
  '503':
    description: Storage/database is unavailable
    content:
      application/json:
        schema:
          type: object
          properties:
            status:
              type: string
              example: "db_unavailable"
          required:
            - status`,
		},
		{
			Method:  "GET",
			Pattern: "/openapi.yaml",
			Handle:  (*Server).openAPI,
			Doc: `
summary: Get OpenAPI 3.1 specification
operationId: getOpenAPISpec
responses:
  '200':
    description: OpenAPI specification file
    content:
      application/yaml:
        schema:
          type: string`,
		},
		{
			Method:  "GET",
			Pattern: "/v1/network",
			Handle:  (*Server).network,
			Doc: `
summary: Discover network parameters and contract IDs
operationId: getNetworkInfo
responses:
  '200':
    description: Network discovery parameters
    content:
      application/json:
        schema:
          $ref: '#/components/schemas/NetworkInfo'`,
		},
		{
			Method:  "GET",
			Pattern: "/v1/assets",
			Handle:  (*Server).listAssets,
			Doc: `
summary: List all tracked assets with coverage and reports
operationId: listAssets
parameters:
  - $ref: '#/components/parameters/MinTier'
responses:
  '200':
    description: List of tracked assets
    content:
      application/json:
        schema:
          type: object
          properties:
            assets:
              type: array
              items:
                $ref: '#/components/schemas/Asset'
          required:
            - assets
  '400':
    $ref: '#/components/responses/InvalidRequest'`,
		},
		{
			Method:  "GET",
			Pattern: "/v1/assets/{sac}",
			Handle:  (*Server).getAsset,
			Doc: `
summary: Get details, latest supply, reports, and coverage for a specific asset
operationId: getAsset
parameters:
  - $ref: '#/components/parameters/SAC'
  - $ref: '#/components/parameters/MinTier'
responses:
  '200':
    description: Asset details and current status
    content:
      application/json:
        schema:
          $ref: '#/components/schemas/Asset'
  '400':
    $ref: '#/components/responses/InvalidRequest'
  '404':
    $ref: '#/components/responses/AssetNotFound'`,
		},
		{
			Method:  "GET",
			Pattern: "/v1/assets/{sac}/supply",
			Handle:  (*Server).supplyHistory,
			Doc: `
summary: Get historical supply snapshots for an asset
operationId: getSupplyHistory
parameters:
  - $ref: '#/components/parameters/SAC'
  - $ref: '#/components/parameters/Limit'
responses:
  '200':
    description: Supply history snapshots
    content:
      application/json:
        schema:
          type: object
          properties:
            supply:
              type: array
              items:
                $ref: '#/components/schemas/Supply'
          required:
            - supply
  '400':
    description: Invalid limit parameter, or sac is not a contract strkey
    content:
      application/json:
        schema:
          $ref: '#/components/schemas/ErrorResponse'
  '404':
    $ref: '#/components/responses/AssetNotFound'`,
		},
		{
			Method:  "GET",
			Pattern: "/v1/assets/{sac}/reports",
			Handle:  (*Server).reportHistory,
			Doc: `
summary: Get historical reserve reports for an asset
operationId: getReportHistory
parameters:
  - $ref: '#/components/parameters/SAC'
  - $ref: '#/components/parameters/Limit'
responses:
  '200':
    description: Reserve report history
    content:
      application/json:
        schema:
          type: object
          properties:
            reports:
              type: array
              items:
                $ref: '#/components/schemas/Report'
          required:
            - reports
  '400':
    description: Invalid limit parameter, or sac is not a contract strkey
    content:
      application/json:
        schema:
          $ref: '#/components/schemas/ErrorResponse'
  '404':
    $ref: '#/components/responses/AssetNotFound'`,
		},
		{
			Method:  "GET",
			Pattern: "/v1/assets/{sac}/succession",
			Handle:  (*Server).assetSuccession,
			Doc: `
summary: Follow an asset's alias chain to the asset that replaced it
description: >-
  Follows asset_aliased registrations from the asset to the first asset with
  no alias. The contract itself follows one alias, so contract_resolves_to is
  the asset coverage() reads for this one on chain; canonical is where the
  whole chain ends. A chain that loops back on itself, or is longer than
  max_hops, has no canonical asset. predecessors lists the assets that name
  this one as their successor, newest first.
operationId: getAssetSuccession
parameters:
  - $ref: '#/components/parameters/SAC'
  - name: max_hops
    in: query
    required: false
    description: Most aliases to follow (1-64)
    schema:
      type: integer
      minimum: 1
      maximum: 64
      default: 16
responses:
  '200':
    description: The asset's succession chain
    content:
      application/json:
        schema:
          $ref: '#/components/schemas/Succession'
  '400':
    $ref: '#/components/responses/InvalidRequest'
  '404':
    $ref: '#/components/responses/AssetNotFound'
  '501':
    description: The configured store does not index asset succession
    content:
      application/json:
        schema:
          $ref: '#/components/schemas/ErrorResponse'`,
		},
		{
			Method:  "GET",
			Pattern: "/v1/assets/frozen",
			Handle:  (*Server).frozenAssets,
			Doc: `
summary: List assets currently frozen on chain
description: >-
  Assets the coverage ledger refuses new reports for (asset_frozen without a
  later asset_unfrozen), most recently frozen first. successor is the asset's
  registered alias, if any. X-Total-Count is the number of frozen assets.
operationId: listFrozenAssets
parameters:
  - $ref: '#/components/parameters/Limit'
  - name: offset
    in: query
    required: false
    description: Number of rows to skip
    schema:
      type: integer
      minimum: 0
      default: 0
responses:
  '200':
    description: One page of frozen assets
    headers:
      X-Total-Count:
        description: Number of frozen assets
        schema:
          type: integer
    content:
      application/json:
        schema:
          type: object
          properties:
            frozen_assets:
              type: array
              items:
                $ref: '#/components/schemas/FrozenAsset'
            next_offset:
              type: integer
              description: Offset of the next page; absent on the last page
          required:
            - frozen_assets
  '400':
    $ref: '#/components/responses/InvalidRequest'
  '501':
    description: The configured store does not index asset freezes
    content:
      application/json:
        schema:
          $ref: '#/components/schemas/ErrorResponse'`,
		},
		{
			Method:  "GET",
			Pattern: "/v1/assets/{sac}/tags",
			Handle:  (*Server).assetTags,
			Doc: `
summary: Get an asset's on-chain tags
operationId: getAssetTags
parameters:
  - $ref: '#/components/parameters/SAC'
responses:
  '200':
    description: The asset's current tags in name order; empty when it has none
    content:
      application/json:
        schema:
          type: object
          properties:
            sac:
              type: string
            tags:
              type: array
              items:
                type: string
          required:
            - sac
            - tags
  '400':
    $ref: '#/components/responses/InvalidRequest'
  '404':
    $ref: '#/components/responses/AssetNotFound'
  '501':
    description: The configured store does not index asset tags
    content:
      application/json:
        schema:
          $ref: '#/components/schemas/ErrorResponse'`,
		},
		{
			Method:  "GET",
			Pattern: "/v1/tags",
			Handle:  (*Server).listTags,
			Doc: `
summary: List the asset tags in use
description: Every tag at least one asset carries, most used first.
operationId: listTags
responses:
  '200':
    description: Tags and their asset counts
    content:
      application/json:
        schema:
          type: object
          properties:
            tags:
              type: array
              items:
                $ref: '#/components/schemas/TagCount'
          required:
            - tags
  '501':
    description: The configured store does not index asset tags
    content:
      application/json:
        schema:
          $ref: '#/components/schemas/ErrorResponse'`,
		},
		{
			Method:  "GET",
			Pattern: "/v1/tags/{tag}/assets",
			Handle:  (*Server).tagAssets,
			Doc: `
summary: List the assets carrying a tag
description: >-
  Assets whose current on-chain tag set includes the tag, by asset code. Tags
  are case-sensitive Soroban symbols. X-Total-Count is the number of assets
  carrying the tag.
operationId: listAssetsByTag
parameters:
  - name: tag
    in: path
    required: true
    schema:
      type: string
      pattern: '^[A-Za-z0-9_]{1,32}$'
      example: stablecoin
  - $ref: '#/components/parameters/Limit'
  - name: offset
    in: query
    required: false
    description: Number of rows to skip
    schema:
      type: integer
      minimum: 0
      default: 0
responses:
  '200':
    description: One page of tagged assets
    headers:
      X-Total-Count:
        description: Number of assets carrying the tag
        schema:
          type: integer
    content:
      application/json:
        schema:
          type: object
          properties:
            tag:
              type: string
            assets:
              type: array
              items:
                $ref: '#/components/schemas/TaggedAsset'
            next_offset:
              type: integer
              description: Offset of the next page; absent on the last page
          required:
            - tag
            - assets
  '400':
    $ref: '#/components/responses/InvalidRequest'
  '501':
    description: The configured store does not index asset tags
    content:
      application/json:
        schema:
          $ref: '#/components/schemas/ErrorResponse'`,
		},
		{
			Method:  "GET",
			Pattern: "/v1/reporters",
			Handle:  (*Server).reporters,
			Doc: `
summary: List registered reporters and their roles
operationId: listReporters
responses:
  '200':
    description: List of registered reporters
    content:
      application/json:
        schema:
          type: object
          properties:
            reporters:
              type: array
              items:
                $ref: '#/components/schemas/Reporter'
          required:
            - reporters`,
		},
		{
			Method:  "GET",
			Pattern: "/v1/breakdowns/{hash}",
			Handle:  (*Server).breakdown,
			Doc: `
summary: Get raw supply breakdown by hash
operationId: getBreakdown
parameters:
  - $ref: '#/components/parameters/BreakdownHash'
responses:
  '200':
    description: Raw JSON breakdown served verbatim
    content:
      application/json:
        schema:
          type: object
  '400':
    description: Hash is not 64 hex characters
    content:
      application/json:
        schema:
          $ref: '#/components/schemas/ErrorResponse'
  '404':
    description: Breakdown hash not found
    content:
      application/json:
        schema:
          $ref: '#/components/schemas/ErrorResponse'`,
		},
		{
			Method:  "POST",
			Pattern: "/v1/webhooks",
			Handle:  (*Server).createWebhook,
			Doc: `
summary: Register an issuer TOML change webhook
operationId: createWebhook
security:
  - WebhookAdminAuth: []
requestBody:
  required: true
  content:
    application/json:
      schema:
        type: object
        properties:
          url:
            type: string
            format: uri
            example: "https://example.com/plimsoll-hook"
        required: [url]
responses:
  '201':
    description: Webhook created; secret is shown only in this response
    content:
      application/json:
        schema:
          $ref: '#/components/schemas/CreatedWebhook'
  '400':
    description: Invalid URL or request body
    content:
      application/json:
        schema:
          $ref: '#/components/schemas/ErrorResponse'
  '401':
    $ref: '#/components/responses/Unauthorized'
  '503':
    $ref: '#/components/responses/WebhooksNotConfigured'`,
		},
		{
			Method:  "GET",
			Pattern: "/v1/webhooks",
			Handle:  (*Server).listWebhooks,
			Doc: `
summary: List registered webhooks without their secrets
operationId: listWebhooks
security:
  - WebhookAdminAuth: []
responses:
  '200':
    description: Registered webhook destinations
    content:
      application/json:
        schema:
          type: object
          properties:
            webhooks:
              type: array
              items:
                $ref: '#/components/schemas/Webhook'
          required: [webhooks]
  '401':
    $ref: '#/components/responses/Unauthorized'
  '503':
    $ref: '#/components/responses/WebhooksNotConfigured'`,
		},
		{
			Method:  "DELETE",
			Pattern: "/v1/webhooks/{id}",
			Handle:  (*Server).deleteWebhook,
			Doc: `
summary: Delete a registered webhook
operationId: deleteWebhook
security:
  - WebhookAdminAuth: []
parameters:
  - $ref: '#/components/parameters/WebhookID'
responses:
  '204':
    description: Webhook deleted
  '400':
    description: Invalid webhook ID
  '401':
    $ref: '#/components/responses/Unauthorized'
  '404':
    description: Webhook not found`,
		},
	}
}

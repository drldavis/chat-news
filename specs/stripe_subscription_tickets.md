# Stripe Monetization Epic Breakdown

The following tickets decompose the planned Stripe monetization work into focused, independently actionable units. Each ticket includes the context and acceptance criteria required for another contributor to execute without further guidance.

## Ticket 1: Persist Subscription & Usage Metadata
- **Status:** Completed via `migrations/000010_subscription_metadata.*` and the expanded `types.User`/`store.UserStore` APIs.
- **Goal:** Extend the data layer so the application can persist a user's subscription status and daily chat usage counters.
- **Context (original):** `types.User` and the backing store initially only tracked Firebase auth identifiers and token usage without plan tiers or per-day usage accounting.
- **Scope & Tasks:**
  - Add a migration (or set of migrations) introducing columns/tables for subscription plan, Stripe customer/subscription IDs, renewal timestamps, and daily article/request counts.
  - Update relevant store packages to read/write the new fields.
  - Extend `types.User` (and any DTOs returned via APIs) to include the added metadata.
  - Document the new schema in `PROJECT_ARCHITECTURE.md`.
- **Acceptance Criteria:** Database schema supports subscription metadata; user-loading code surfaces the new fields; documentation reflects the additions; tests cover store changes.

## Ticket 2: Configuration & Environment Wiring for Stripe
- **Status:** Completed; Stripe config is part of `config.Config` with `config.*.json` entries and Secret Manager wiring in `main.go`.
- **Goal:** Introduce Stripe configuration (keys, price IDs, usage caps) for both development and production environments.
- **Context (original):** The configuration structs had no Stripe awareness; the goal was to establish consistent configuration across `config.local.json`, `config.dev.json`, deployment manifests, and Secret Manager.
- **Scope & Tasks:**
  - Extend `config.Config` to include Stripe secret key, publishable key, webhook signing secret, plan price IDs, and tier usage caps.
  - Update configuration loading paths (`main.go`, config files, Terraform/Secret Manager references) to supply the new values.
  - Ensure local/dev configs point at Stripe test-mode resources; document how production secrets are obtained via Secret Manager.
  - Add configuration documentation to `PROJECT_ARCHITECTURE.md` describing required keys per environment.
- **Acceptance Criteria:** Application boots with Stripe configuration in both local and deployed settings; documentation outlines the environment separation; tests updated if configuration parsing changes.

## Ticket 3: Stripe Client Wrapper & Service Skeleton
- **Status:** Completed; see `connection/stripe.go` and `service/subscription.go` wired in `main.go`.
- **Goal:** Create a dedicated Stripe client wrapper and foundational subscription service to encapsulate billing interactions.
- **Context (original):** The codebase used specialized connection packages (e.g., for OpenAI) but lacked a dedicated Stripe wrapper to keep billing logic isolated.
- **Scope & Tasks:**
  - Add a `connection/stripe.go` (or similar) that initializes the Stripe SDK with configuration data.
  - Introduce a `service/subscription` package with interfaces for plan lookup, checkout session creation, and webhook dispatch.
  - Wire the new service into `main.go`, passing configuration and dependencies.
  - Include unit tests or fakes that exercise the service scaffolding.
- **Acceptance Criteria:** Stripe client wrapper exists; subscription service compiles with basic method stubs; dependency wiring is in place; tests cover initialization logic.

## Ticket 4: Checkout, Portal, and Webhook Handlers
- **Status:** Completed; handlers live in `handler/billing.go` and `handler/stripe_webhook.go` with routes registered in `main.go`.
- **Goal:** Expose HTTP endpoints for starting Stripe Checkout, launching the customer portal, and receiving Stripe webhooks.
- **Context (original):** After the service skeleton, REST handlers were needed to map user actions into Stripe API calls and process webhook events to keep subscription state in sync.
- **Scope & Tasks:**
  - Implement REST handlers for creating checkout sessions and customer portal sessions, ensuring authentication and plan selection logic is enforced.
  - Add a webhook endpoint that verifies signatures, parses events, and delegates to the subscription service for state updates.
  - Register the routes in the main router and update API docs/specs if applicable.
  - Add tests covering happy paths and failure cases for each handler.
- **Acceptance Criteria:** Authenticated users can obtain checkout and portal URLs; webhook events update subscription state; handler tests pass.

## Ticket 5: Daily Usage Tracking & Enforcement
- **Goal:** Enforce plan-specific limits on chat requests and distinct article conversations.
- **Context:** The existing in-memory limiter only applies an hourly request cap and is unaware of plan tiers. Persistent usage tracking is required to honor daily limits and to work across replicas.
- **Scope & Tasks:**
  - Implement persistent tracking for per-user daily request counts and per-article chat usage (leveraging the schema from Ticket 1).
  - Replace or augment the current in-memory limiter in `ChatService` with plan-aware checks.
  - Ensure counters increment after successful OpenAI interactions and reset on day boundaries.
  - Update or add tests that cover free vs. paid enforcement scenarios.
- **Acceptance Criteria:** Free and paid users experience their respective daily limits; counts persist beyond process restarts; automated tests validate the behaviour.

## Ticket 6: Auth Middleware & WebSocket Plan Awareness
- **Goal:** Surface subscription state to both REST and WebSocket flows so that quota enforcement and paywall messaging can occur consistently.
- **Context:** Authentication currently only establishes the Firebase user identity. Plan data needs to be fetched and attached to request contexts and WebSocket sessions.
- **Scope & Tasks:**
  - Update auth middleware to fetch subscription snapshots during request authentication and expose them through context helpers.
  - Modify WebSocket initialization to reject connections when quotas are exhausted and to provide structured error payloads the UI can interpret.
  - Add tests for the middleware and WebSocket handshake logic.
- **Acceptance Criteria:** Downstream handlers/services can access subscription info via context; WebSocket connections respect plan limits; tests cover success and denial paths.

## Ticket 7: Frontend Subscription Awareness & Paywall UX
- **Goal:** Update the frontend to reflect subscription status, usage remaining, and upgrade calls-to-action.
- **Context:** The UI currently treats all users the same. We need to fetch plan data, gate chat entry points, and display usage counters.
- **Scope & Tasks:**
  - Extend the auth/user state hooks (e.g., `useAuth`) to retrieve subscription and usage data from the backend.
  - Update header/menus to display plan information and an upgrade button.
  - Gate chat UI components (feed chat buttons, chat input) when quotas are reached, presenting upgrade messaging instead.
  - Surface remaining usage counters within the chat or feed interface.
  - Add frontend tests covering the new states if applicable.
- **Acceptance Criteria:** UI reflects plan status; upgrade prompts appear when appropriate; chat controls disable when limits are hit; tests/screenshots demonstrate the states.

## Ticket 8: Billing Settings Page & Stripe Redirect Flow
- **Goal:** Provide a dedicated UI flow for managing billing actions (subscribe, manage subscription) using the new backend endpoints.
- **Context:** Users will need a settings page to initiate checkout or reach the customer portal.
- **Scope & Tasks:**
  - Implement a billing/settings page with buttons that call the checkout and portal endpoints, handling redirects and error states.
  - Ensure anonymous users are prompted to authenticate before accessing billing features.
  - Add routing and navigation hooks to expose the new page.
  - Include tests or manual QA notes verifying the redirect flow.
- **Acceptance Criteria:** Authenticated users can start checkout or open the portal from the UI; unauthenticated access is blocked or redirected; documentation/screenshots capture the new page.

## Ticket 9: Operations & Documentation Rollout
- **Goal:** Document and operationalize the end-to-end monetization setup for future maintainers.
- **Context:** Introducing billing requires clear runbooks for configuring environments, rotating keys, and understanding daily limit resets.
- **Scope & Tasks:**
  - Update `PROJECT_ARCHITECTURE.md` (and other relevant docs) with plan definitions, configuration variables, and deployment steps.
  - Provide guidance on setting up Stripe webhook endpoints per environment.
  - Document procedures for backfilling existing users with default plans and resetting counters during rollout.
  - Outline monitoring/alerting considerations for billing failures or quota enforcement anomalies.
- **Acceptance Criteria:** Documentation exists that enables new engineers to deploy and operate the billing features; operational runbooks cover key scenarios.

## Ticket 10: Follow-up Analytics & Experimentation Hooks (Optional)
- **Goal:** Prepare optional instrumentation work that can be picked up after core monetization launches.
- **Context:** Understanding usage patterns will help tune limits and pricing tiers over time.
- **Scope & Tasks:**
  - Identify analytics events (e.g., checkout initiated, quota hit) and outline where to emit them.
  - Draft a plan for A/B testing different limits or messaging, noting dependencies on analytics tooling.
  - Document open questions or metrics needed before adjusting plan thresholds.
- **Acceptance Criteria:** A concise backlog item describing analytics/experimentation follow-up is captured, ready for prioritization once core billing ships.

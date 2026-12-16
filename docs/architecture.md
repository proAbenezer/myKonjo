# myKonjo
## Product Requirements and System Architecture Document

**Version:** 0.1
**Status:** Initial Design
**Project type:** AI Companion Application
**Initial target:** Web application
**Backend language:** Go
**Database:** PostgreSQL

---

# 1. Project Overview

## 1.1 What is myKonjo?

myKonjo is an AI-powered companion application that allows users to interact with a customizable fictional AI girlfriend through natural, ongoing conversations.

Unlike a conventional chatbot, myKonjo is designed around a persistent character with a consistent personality, relationship configuration, conversation history, and eventually long-term memory.

The application will initially provide a predefined anime-style girlfriend character. Users will be able to customize aspects of her personality, relationship dynamics, and behavior through configuration options and their own descriptions.

The AI will use this information, together with the user's profile and conversation history, to generate personalized responses.

The initial product will focus on text-based conversations and a 3D anime avatar. Voice interaction and more advanced avatar customization will be introduced in future versions.

## 1.2 Product Vision

Build an interactive AI companion that:

- Maintains a consistent personality.
- Remembers relevant information about the user.
- Maintains continuity across separate conversations.
- Responds according to the configured relationship dynamics.
- Supports natural, ongoing conversations.
- Provides an interactive anime-style 3D avatar.
- Allows users to personalize the character.
- Supports different AI providers without tying the application to one model.

The long-term objective is to make myKonjo feel like a persistent, personalized companion rather than a chatbot that forgets everything between interactions.

## 1.3 Initial Audience

The first release will be shared with a small audience through the developer's YouTube channel.

Expected initial audience: approximately 10–20 users.

The initial architecture should be reliable and secure without introducing unnecessary infrastructure or premature scalability complexity.

---

# 2. Product Scope

## 2.1 Initial Release

The first version will include:

1. User registration and authentication.
2. User profile management.
3. One girlfriend character per account.
4. A predefined girlfriend character.
5. Character personality customization.
6. Relationship dynamics configuration.
7. User-provided character descriptions.
8. Separate conversation sessions.
9. Persistent conversation history.
10. AI-powered text conversations.
11. Multiple AI provider support through an abstraction layer.
12. A predefined 3D anime avatar.
13. Basic user settings.
14. Secure storage of user data.

## 2.2 Features Deferred to Future Versions

The following features are part of the longer-term vision but are not required for the first release:

- Multiple girlfriend characters per account.
- User-created characters from scratch.
- Custom avatar creation.
- Advanced avatar appearance customization.
- Voice conversations.
- Speech-to-text.
- Text-to-speech.
- Advanced facial expressions and lip synchronization.
- Automatic memory extraction.
- User-managed long-term memories.
- Semantic memory retrieval.
- Vector search.
- Advanced relationship progression.
- Additional languages, including Amharic.
- Mobile applications.

The initial system should avoid architectural decisions that unnecessarily prevent these features from being introduced later.

---

# 3. User and Character System

## 3.1 User Accounts

Each user must have an authenticated account.

Users should not be able to access the application's protected functionality without authentication.

An account will initially have one associated girlfriend.

The database should nevertheless support multiple character relationships in the future.

## 3.2 User Profile

Each user should have a profile containing information they voluntarily provide.

Potential profile fields:

- Display name.
- Personal description.
- Interests.
- Hobbies.
- Communication preferences.
- Things they like.
- Things they dislike.
- Additional personal information they choose to share.

The profile provides context that helps the AI respond more naturally.

Users should be able to edit their profiles.

## 3.3 Girlfriend Character

The initial release will provide a predefined character.

The character will have a complete personality description, including:

- Name.
- Age, explicitly an adult fictional character.
- Background.
- Personality.
- Interests.
- Communication style.
- Likes and dislikes.
- Behavioral characteristics.
- Appearance.
- Character-specific instructions.

The character's default definition should be maintained independently from individual users' customizations.

This prevents one user's configuration from modifying the default character for everyone.

Character definitions are also versioned. Publishing a change to the default
character creates a new version; existing relationships remain pinned to the
version they were created against. This prevents an update by the developer from
silently changing an existing user's companion, and allows "adopt the new
version?" to become a product feature later.

## 3.4 Character Customization

Users should be able to add their own descriptions of the girlfriend.

For example:

- Make her more playful.
- Make her more affectionate.
- Give her a sarcastic sense of humor.
- Make her more confident.
- Have her enjoy anime and gaming.

The system should combine the predefined character personality with the user's additional instructions.

The user's customization should not permanently modify the original character definition.

## 3.5 Personality Traits

Users should be able to select personality traits.

Examples:

- Playful.
- Shy.
- Confident.
- Affectionate.
- Sarcastic.
- Introverted.
- Extroverted.
- Protective.
- Nurturing.
- Energetic.

Users should be able to combine multiple compatible traits.

## 3.6 Relationship Configuration

The initial relationship type will be girlfriend.

Relationship dynamics should be separate from personality traits.

Examples of dynamics:

- Dominant.
- Submissive.
- Nurturing.
- Protective.
- Mommy-style dynamic.

These are configuration dimensions rather than mutually exclusive relationship types.

The system should support combinations.

For example, a user might configure a character as:

- Relationship: Girlfriend.
- Personality: Confident, playful, affectionate.
- Dynamics: Dominant, nurturing.
- Communication: Teasing and caring.

## 3.7 Appearance and Aesthetic

The initial character will have a predefined normal anime-girl appearance.

Aesthetic customization options may eventually include:

- Goth.
- Elegant.
- Casual.
- Alternative anime styles.

These options are not required in the first release.

---

# 4. Conversation System

## 4.1 Conversation Sessions

Conversations must be separated into individual sessions.

A user should be able to start a new conversation without deleting previous conversations.

Each session should have:

- A unique identifier.
- A user identifier.
- An associated character relationship.
- A title.
- A selected interaction mode.
- A creation timestamp.
- An update timestamp.

## 4.2 Conversation History

Messages must be persisted in PostgreSQL.

Each message should contain:

- Unique message identifier.
- Session identifier.
- Message role.
- Message content.
- Creation timestamp.
- Token count, when available.
- A lifecycle status (see 4.2.1).

Supported message roles initially:

- User.
- Assistant.

### 4.2.1 Message Lifecycle

Responses are streamed, so an assistant message exists in a non-final state between
the moment generation starts and the moment it finishes. The system must represent
this explicitly rather than writing a placeholder or losing partial output.

Message status values:

- `pending` — the user message has been accepted; generation has not started.
- `streaming` — generation is in progress; content is partial and may still change.
- `complete` — generation finished normally.
- `failed` — generation aborted due to a provider, network, or validation error.
- `cancelled` — the user navigated away or stopped generation.

Rules:

- Only `complete` messages are treated as finished conversation history.
- User messages are created directly as `complete`.
- Assistant messages are created as `streaming` before the first token is sent, so
  their identifier can be delivered to the frontend immediately.
- On client disconnect or provider error, the partial content is persisted with
  `failed` or `cancelled` rather than discarded.
- `failed` and `cancelled` messages are not replayed to the AI provider as history
  unless they contain content the user has seen.
- Exactly one assistant message may be streaming per session at a time.

The system should preserve conversation history when users leave and return.

## 4.3 Interaction Modes

Users should be able to choose how the AI behaves during a conversation.

Potential initial modes:

- Romantic.
- Casual.
- Playful.
- Supportive.
- Roleplay.

The interaction mode should influence the AI's response style without replacing the character's underlying personality.

The selected mode should be stored with the conversation session.

## 4.4 Conversation Continuity

The AI should use relevant previous messages to understand the current conversation.

The entire conversation should not necessarily be sent to the AI provider on every request.

The application will eventually use context selection, token budgeting, and conversation summaries to manage long conversations efficiently.

---

# 5. AI Architecture

## 5.1 Overview

myKonjo will initially use existing third-party language models rather than training its own model.

The backend will provide an AI orchestration layer that manages communication between the application and external AI providers.

The application must not be tightly coupled to one provider.

## 5.2 AI Processing Pipeline

When a user sends a message, the following process should occur:

1. The frontend submits the message.
2. The backend authenticates the user.
3. The conversation service validates the session.
4. The context manager retrieves the relevant information.
5. The prompt builder constructs the AI request.
6. The orchestrator selects the configured AI provider and model.
7. The provider adapter sends the request.
8. The provider generates a response.
9. The conversation service creates the assistant message with status `streaming`
   before the first token, so its identifier is known to the client.
10. The backend streams the response to the frontend.
11. The conversation service persists each chunk and marks the message `complete`,
    `failed`, or `cancelled` when the stream ends.

## 5.3 AI Context

The AI should receive multiple categories of context.

### Character context

- Character identity.
- Personality description.
- Background.
- Interests.
- Communication style.
- Character instructions.

### User context

- Display name.
- Personal description.
- Interests.
- Preferences.
- Relevant personal information.

### Relationship context

- Relationship type.
- Relationship dynamics.
- Custom relationship description.

### Interaction context

- Current interaction mode.
- User's message.
- Recent conversation messages.
- Relevant memories when available.

## 5.4 Context Manager

The context manager is responsible for collecting relevant information before generating a response.

It should not blindly retrieve and send all user data.

Instead, it should retrieve only information relevant to the current request.

## 5.5 Prompt Builder

The prompt builder combines character instructions, user information, relationship configuration, interaction mode, and conversation history.

It produces a structured request compatible with the selected AI model.

The prompt builder should keep the following concepts separate:

- Permanent character identity.
- User customization.
- Relationship configuration.
- Current interaction mode.
- Conversation history.

This separation makes the system easier to maintain and modify.

## 5.6 AI Orchestrator

The orchestrator controls the generation process.

Responsibilities:

- Provider selection.
- Model selection.
- Token budgeting.
- Streaming.
- Timeout management.
- Error handling.
- Retry policies.
- Usage tracking.

## 5.7 Provider Abstraction

The application should define a common internal AI provider interface.

Individual provider implementations will translate the application's requests into the appropriate provider API format.

Potential providers:

- Google Gemini — selected for the first release. Google exposes an
  OpenAI-compatible endpoint, so the same adapter serves it and later providers.
- xAI.
- OpenAI.
- OpenRouter.
- Other compatible providers.

Provider selection is configuration, not architecture. Switching provider should
require a base URL, a model name, and a credential, with no change to the
conversation service.

The conversation service should not directly depend on provider-specific implementations.

## 5.8 Streaming

The application should support streaming AI responses.

Instead of waiting for the complete response, the frontend should receive generated text progressively.

Server-Sent Events (SSE) are the proposed initial transport mechanism.

## 5.9 AI Provider Configuration

Version 1 uses a single server-side provider credential. Users do not supply
credentials.

Bring Your Own Key (BYOK) is deferred to version 2. It becomes worthwhile once
the application has users beyond the developer, because it moves inference cost
to the user and avoids a shared key acting as a device-wide bottleneck.

If BYOK is implemented:

- Credentials are encrypted at rest and decrypted only inside the provider
  adapter.
- Encryption keys live outside the database.
- Users can replace or delete their credential at any time.

For version 1, cost is controlled by a per-user daily message cap and a global
monthly spend ceiling rather than by distributing keys.

The application must clearly explain that API usage may incur charges from the selected provider.

---

# 6. Memory System

## 6.1 Memory Design

The long-term memory system will use a hybrid approach.

It will combine explicit user-provided memories and automatically identified information.

This feature is planned for a future development phase.

## 6.2 Explicit Memories

Users should be able to tell myKonjo to remember something.

For example:

"Remember that my favorite anime character is Usopp."

The application should store this information as a memory.

## 6.3 Automatic Memory Extraction

The application should eventually identify potentially important information from conversations.

Examples:

- Personal preferences.
- Important events.
- Interests.
- Long-term goals.
- Important relationship-related context.

Automatically extracted information should not automatically be treated as confirmed fact.

## 6.4 Memory Management

Users should eventually be able to:

- View saved memories.
- Edit memories.
- Delete memories.
- Disable automatic memory extraction.
- Understand whether information was explicitly provided or inferred.

## 6.5 Memory Retrieval

Relevant memories should be supplied to the AI when generating responses.

The initial release will not implement a complicated memory pipeline.

## 6.6 Vector Search

Vector search is not required initially.

PostgreSQL will be used for structured data and conversation storage.

When semantic memory retrieval becomes necessary, we can evaluate pgvector.

Vector search is a retrieval technique, not a complete memory system.

---

# 7. Database Architecture

## 7.1 Database Technology

PostgreSQL is the proposed relational database.

The Go backend will use pgx for PostgreSQL communication.

Database migrations will be managed using Goose or another selected migration tool.

## 7.2 Initial Tables

### users

Stores account and authentication information.

Proposed columns:

- id
- email
- password_hash
- created_at
- updated_at

### user_profiles

Stores user-provided personal information.

Proposed columns:

- user_id
- display_name
- description
- interests
- preferences
- created_at
- updated_at

### characters

Stores predefined character definitions.

Character definitions are immutable once published. Editing a character creates a
new version rather than mutating an existing row, so an existing user's companion
does not change personality without their knowledge.

Proposed columns:

- id
- slug
- version — integer, incremented on every published change.
- name
- description
- personality
- background
- appearance
- avatar_path
- system_instructions
- safety_notes
- is_current — boolean, exactly one current version per slug.
- created_at
- updated_at

### relationships

Connects users with their characters and holds every user-specific customization
in one place.

Proposed columns:

- id
- user_id
- character_id
- character_version — the character version this relationship was created against.
- relationship_type
- selected_traits — `text[]` with a CHECK constraint against the trait catalog.
- dynamics — `text[]` with a CHECK constraint against the dynamics catalog.
- communication_preferences
- custom_description
- custom_instructions
- created_at
- updated_at

A partial unique index on `user_id` enforces one relationship per account for the
initial release. Removing that index later is the migration that enables multiple
characters.

Note: the former `character_settings` table has been merged into `relationships`.
The split created an ambiguous boundary between "dynamics" and "communication
preferences" without adding a distinct concept.

### character_settings

Stores user-specific character customizations.

Proposed columns:

- id
- relationship_id
- selected_traits
- communication_preferences
- custom_instructions
- created_at
- updated_at

### chat_sessions

Stores individual conversation sessions.

Proposed columns:

- id
- user_id
- relationship_id
- title
- interaction_mode
- created_at
- updated_at

### messages

Stores individual conversation messages.

Proposed columns:

- id — application-generated UUIDv7, so the identifier exists before the write.
- session_id
- seq — monotonic ordering key (`bigint GENERATED ALWAYS AS IDENTITY`). History is
  ordered by `seq`, never by `created_at`, because equal timestamps would reorder.
- role — constrained to `user` or `assistant`.
- content — `text NOT NULL DEFAULT ''`; empty while a message is `pending`.
- status — constrained to `pending`, `streaming`, `complete`, `failed`, `cancelled`
  as defined in 4.2.1.
- parent_message_id — nullable self-reference; supports regenerate and
  edit-and-resend without a schema change later.
- metadata — `jsonb`, nullable. Holds provider, model, finish reason, latency, and
  the avatar emotion tag described in 10.4 (stored from the first release even
  before the avatar consumer exists).
- token_count — nullable integer.
- created_at
- updated_at
- deleted_at — nullable; soft deletion so user-initiated conversation deletion does
  not destroy usage records or break audit trails.

Indexes:

- `(session_id, seq)` for ordered history reads.
- `(session_id)` partial on `status = 'streaming'` to detect orphaned in-flight
  messages after a restart.

### ai_provider_configs

Stores AI provider configuration metadata.

Proposed columns:

- id
- user_id
- provider
- model
- encrypted_credential_reference
- configuration
- created_at
- updated_at

Raw API keys must not be stored in ordinary plaintext database fields.

### usage_records

Tracks AI usage.

Proposed columns:

- id
- user_id
- provider
- model
- input_tokens
- output_tokens
- created_at

### auth_sessions

Stores server-side authentication sessions.

Proposed columns:

- id
- user_id
- token_hash — the session token is stored hashed, never in plaintext.
- created_at
- expires_at
- revoked_at — nullable; supports logout-everywhere and revocation.
- user_agent
- ip

### password_reset_tokens

Stores short-lived password reset tokens.

Proposed columns:

- id
- user_id
- token_hash
- created_at
- expires_at
- used_at — nullable.

### Future memories table

Will store:

- id
- user_id
- relationship_id
- content
- category
- source_type
- confidence
- created_at
- updated_at

This table is planned for a future phase.

## 7.3 Database Design Principles

- Every table should have a primary key.
- Foreign keys should enforce relationships.
- User-owned records must be isolated.
- Appropriate indexes should be created.
- Use database constraints for important invariants.
- Store timestamps consistently in UTC.
- Use migrations to manage schema changes.
- Avoid unnecessary duplication of data.

The initial one-girlfriend-per-account rule should be enforced by a database constraint, while the overall relationship model should allow future expansion.

---

# 8. Security and Privacy

Security is a core system requirement.

## 8.1 Authentication

Users must authenticate before accessing protected application resources.

The backend must validate authentication on every protected request.

## 8.2 Password Security

Passwords must never be stored in plaintext.

Argon2id is the proposed password hashing algorithm.

Password hashes should be stored in the users table.

## 8.3 Authorization

Authentication establishes who the user is.

Authorization determines what that user can access.

Every user-owned resource must be checked against the authenticated user's identity.

The backend must never trust a user ID supplied by the frontend as proof of ownership.

## 8.4 Session Security

Use secure, HTTP-only, SameSite cookies for browser authentication.

Authentication sessions should support expiration and revocation.

## 8.5 API Key Security

If BYOK is implemented:

- Encrypt credentials at rest.
- Keep encryption keys outside the database.
- Never expose stored API keys to the frontend after saving.
- Never log credentials.
- Restrict credential access to the necessary backend components.
- Allow users to replace or delete credentials.

## 8.6 Transport Security

All production communication must use HTTPS.

## 8.7 Input Validation

Validate incoming requests.

Use parameterized SQL queries.

Apply sensible limits to request sizes and message lengths.

## 8.8 Rate Limiting

Implement limits for:

- Authentication attempts.
- Message submissions.
- AI generation requests.
- Other expensive operations.

## 8.9 Privacy

Users should have control over their personal information and conversations.

The application should eventually support:

- Conversation deletion.
- Account deletion.
- Profile editing.
- Memory management.
- Clear disclosure of third-party AI processing.

Conversation contents should not be unnecessarily included in application logs.

## 8.10 Additional Security Measures

- CSRF protection where applicable.
- Security headers.
- Dependency updates.
- Database backups.
- Audit logging for sensitive operations.
- Secure secret management.
- Protection against account enumeration.
- Secure error handling.
- Database access restrictions.

## 8.11 Content Policy and Filtering

The application is a romantic companion experience, but not an explicit one.

- Content is non-explicit (SFW). Affection, teasing, emotional intimacy, and
  romance are in scope. Sexual content is not.
- The character is explicitly an adult, and her age is not user-editable.
- A safety preamble is applied to every request, above all user-supplied text.
  It establishes that the character is fictional, that she does not provide
  medical, legal, or crisis advice, and that she does not claim to be a real
  person.
- The user's customization fields cannot override the safety preamble. The prompt
  builder places the preamble outside the user-modified region.
- Provider safety filters remain enabled. They are not disabled in order to make
  the character feel more real.
- Requests that attempt to reassign the character's age, or to steer the
  conversation toward sexual content involving minors, are rejected before the
  provider call is made.
- When a user discloses self-harm or abuse, the response path steps out of
  character and surfaces support resources instead of continuing the roleplay.

The product owner controls the character definition and therefore the tone. This
section constrains architecture, not taste.

---

# 9. Frontend Architecture

## 9.1 Proposed Technology

React and TypeScript.

## 9.2 Frontend Responsibilities

The frontend will handle:

- Authentication screens.
- User profile settings.
- Character configuration.
- Relationship configuration.
- Conversation list.
- Chat interface.
- Streaming responses.
- AI provider settings.
- 3D avatar rendering.
- Application settings.

## 9.3 Proposed Frontend Structure

```text
frontend/
├── src/
│   ├── app/
│   ├── components/
│   ├── features/
│   │   ├── auth/
│   │   ├── profile/
│   │   ├── character/
│   │   ├── relationships/
│   │   ├── conversations/
│   │   ├── settings/
│   │   └── avatar/
│   ├── services/
│   ├── hooks/
│   ├── types/
│   └── lib/
├── public/
└── package.json
```

This is a proposed organizational structure, not a final implementation requirement.

---

# 10. 3D Avatar Architecture

## 10.1 Initial Avatar

The first release will include one predefined anime-style 3D avatar.

Users will not initially create or customize their own avatar.

## 10.2 Proposed Technology

- Three.js.
- React Three Fiber.
- VRM avatar format.
- A suitable VRM loader and animation library.

## 10.3 Future Capabilities

The avatar system should eventually support:

- Facial expressions.
- Eye movement.
- Idle animations.
- Emotional reactions.
- Lip synchronization.
- Voice-driven animation.
- Customization of appearance.

## 10.4 Separation of Responsibilities

The AI conversation system should not directly control the 3D renderer.

Instead, the backend can eventually return structured metadata describing the response's emotional expression.

The frontend avatar controller can translate that metadata into animations.

This keeps the AI system and visual rendering system independent.

---

# 11. Voice Architecture

Voice is outside the initial release.

Future voice support may include:

- Speech-to-text.
- Text-to-speech.
- Voice selection.
- Streaming audio.
- Interruption handling.
- Conversation turn detection.
- Lip synchronization.

The initial chat architecture should avoid assumptions that prevent voice from being added later.

---

# 12. Backend Architecture

## 12.1 Architecture Style

Modular monolith.

The backend will initially be one deployable Go application with clearly separated internal modules.

Microservices are unnecessary for the expected initial user base.

## 12.2 Proposed Technology

- Go.
- Chi HTTP router.
- PostgreSQL.
- pgx.
- Goose migrations.
- Docker Compose.

## 12.3 Proposed Backend Structure

```text
backend/
├── cmd/
│   └── api/
│       └── main.go
│
├── internal/
│   ├── auth/
│   ├── users/
│   ├── profiles/
│   ├── characters/
│   ├── relationships/
│   ├── conversations/
│   ├── ai/
│   │   ├── context/
│   │   ├── prompts/
│   │   ├── providers/
│   │   └── orchestrator/
│   ├── security/
│   └── usage/
│
├── migrations/
├── configs/
└── go.mod
```

## 12.4 Module Responsibilities

### auth

Registration, login, logout, session management, and authentication middleware.

### users

Account management and user-related operations.

### profiles

User profile creation, retrieval, and updates.

### characters

Predefined character definitions and character configuration.

### relationships

User-character associations and relationship dynamics.

### conversations

Conversation sessions, messages, and conversation history.

### ai

AI context building, prompt construction, provider adapters, and orchestration.

### security

Security utilities, credential encryption, and other shared security functionality.

### usage

Usage tracking, rate limiting integration, and model consumption records.

---

# 13. API Architecture

The backend will expose an HTTP API.

The initial API will need endpoints covering:

## Authentication

- POST /api/v1/auth/register
- POST /api/v1/auth/login
- POST /api/v1/auth/logout
- GET /api/v1/auth/me

## User Profile

- GET /api/v1/profile
- PUT /api/v1/profile

## Character

- GET /api/v1/characters
- GET /api/v1/characters/{id}
- GET /api/v1/catalog — the trait and dynamic slugs accepted by PUT
  /api/v1/relationship, so the frontend never hardcodes the catalog.

## Relationship

- GET /api/v1/relationship
- PUT /api/v1/relationship
- GET /api/v1/relationship/settings
- PUT /api/v1/relationship/settings

## Conversations

- GET /api/v1/conversations
- POST /api/v1/conversations
- GET /api/v1/conversations/{id}
- DELETE /api/v1/conversations/{id}

## Messages

- GET /api/v1/conversations/{id}/messages
- POST /api/v1/conversations/{id}/messages

The message-generation endpoint should support streaming.

## AI Configuration

- GET /api/v1/ai/providers
- GET /api/v1/ai/config
- PUT /api/v1/ai/config
- DELETE /api/v1/ai/config

These are initial API proposals. Request and response schemas will be designed separately.

---

# 14. Development Tools

Proposed tools:

| Purpose | Technology |
|---|---|
| Backend | Go |
| Frontend | React + TypeScript |
| Frontend package manager | pnpm |
| Database | PostgreSQL |
| Database driver | pgx |
| Migrations | Goose |
| API testing | Bruno |
| Database GUI | DBeaver |
| Version control | Git |
| Repository hosting | GitHub |
| Containerization | Docker |
| Local orchestration | Docker Compose |
| Frontend testing | Vitest |
| Browser testing | Playwright |
| Backend testing | Go testing package |

Development should use automated tests and database migrations from the beginning.

---

# 15. Deployment and Infrastructure

The initial deployment should remain simple.

Proposed infrastructure:

- One Go backend instance.
- One PostgreSQL database.
- Static frontend hosting.
- HTTPS.
- Domain name.
- Environment-based configuration.
- Automated database backups.
- Basic application monitoring.

Hosting provider selection remains undecided.

The system should be designed around the initial expected traffic rather than a hypothetical large user base.

---

# 16. Cost Management

The project should minimize the developer's recurring expenses.

BYOK is a potential approach for AI inference costs.

With BYOK, users provide their own API credentials and pay their respective AI providers.

This does not make API usage inherently free.

The developer will still need to account for:

- Hosting.
- Database storage.
- Bandwidth.
- Domain registration.
- Backups.
- Monitoring.

The application should also implement usage limits to protect infrastructure from abuse.

A final billing and provider strategy remains undecided.

---

# 17. Development Roadmap

Development should proceed in controlled phases.

## 17.1 Revised Build Order

The original order placed authentication and profile management before any AI
work. The approved order builds a thin vertical slice first, because the product
risk lives in streaming and prompting rather than in registration.

1. Foundation: repository, Go module, React app, PostgreSQL, Docker Compose,
   migrations, health check.
2. Chat prototype: one hardcoded character, no authentication, real provider,
   real streaming, messages persisted. A deliberately minimal path, used to
   validate the core experience before anything is built around it.
3. Authentication and authorization.
4. Profiles, character customization, relationship configuration.
5. Conversation management and history UI.
6. 3D avatar.
7. Security hardening, testing, deployment.

The phase descriptions below remain the reference for scope. Only their order has
changed.

## Phase 1: Foundation

- Establish repository structure.
- Initialize Go backend.
- Initialize React frontend.
- Configure PostgreSQL.
- Set up Docker Compose.
- Configure environment variables.
- Establish database migrations.
- Implement basic health checks.

## Phase 2: Authentication

- Registration.
- Login.
- Logout.
- Password hashing.
- Session management.
- Authentication middleware.
- Authorization checks.

## Phase 3: User and Character Profiles

- User profiles.
- Predefined character.
- Character descriptions.
- Personality traits.
- Relationship configuration.
- User customization.

## Phase 4: Conversation System

- Create sessions.
- Retrieve sessions.
- Store messages.
- Retrieve message history.
- Delete conversations.
- Implement session-level interaction modes.

## Phase 5: AI Integration

- Define AI provider interface.
- Implement first provider.
- Build context manager.
- Build prompt builder.
- Implement orchestrator.
- Implement streaming.
- Handle provider errors.
- Persist generated responses.

## Phase 6: Chat Interface

- Chat layout.
- Message display.
- Streaming output.
- Conversation history.
- Session navigation.
- Loading and error states.

## Phase 7: 3D Avatar

- Load predefined VRM avatar.
- Render avatar.
- Implement basic animation.
- Connect avatar reactions to application events.

## Phase 8: Security and Testing

- Security review.
- Authorization testing.
- API testing.
- Database testing.
- Browser testing.
- Error handling.
- Rate limiting.
- Backup verification.

## Phase 9: Deployment

- Configure production infrastructure.
- Deploy frontend.
- Deploy backend.
- Configure database.
- Configure HTTPS.
- Set up monitoring.
- Conduct a small beta release.

## Future Phases

- Hybrid memory system.
- Vector search evaluation.
- Voice interaction.
- Avatar customization.
- Multiple characters.
- Amharic language support.

---

# 18. Engineering Principles

The following principles should guide implementation.

1. Prefer simple architecture over unnecessary complexity.
2. Separate application responsibilities into modules.
3. Keep AI provider integrations independent.
4. Keep character definitions separate from user customization.
5. Keep authentication separate from profile management.
6. Persist conversations reliably.
7. Treat user privacy as a core requirement.
8. Use database constraints to protect important invariants.
9. Write tests for important business logic.
10. Use migrations for every database schema change.
11. Avoid premature microservices.
12. Avoid introducing infrastructure without a demonstrated need.
13. Design future extensibility without implementing every future feature immediately.

---

# 19. Decisions Still Requiring Finalization

The following items must be resolved before implementation.

| Decision | Current status |
|---|---|
| Content rating | Decided: non-explicit (romantic, affectionate, SFW). See 8.11. |
| Web-first versus desktop | Web-first recommended, not confirmed |
| React + TypeScript | Proposed |
| Go + Chi | Proposed |
| PostgreSQL + pgx | Proposed |
| Modular monolith | Recommended |
| Authentication session implementation | Decided: opaque server-side sessions stored hashed in `auth_sessions`, delivered as `httpOnly`, `Secure`, `SameSite=Lax` cookies. No JWT. |
| AI provider for first release | Decided: Google Gemini. Accessed through its OpenAI-compatible endpoint so the provider abstraction stays thin. |
| BYOK implementation | Deferred to v2. v1 uses a server-side key with per-user caps and a global spend ceiling. |
| API credential encryption strategy | Undecided |
| Exact character definition | Undecided |
| Exact personality trait catalog | Undecided |
| Initial interaction modes | To be finalized |
| VRM model and license | Undecided |
| Hosting provider | Undecided |
| Memory implementation | Deferred |
| Voice implementation | Deferred |

---

# 20. Definition of the Initial Product

The first release of myKonjo should allow a user to:

1. Create an account.
2. Log in securely.
3. Configure their personal profile.
4. Interact with a predefined anime girlfriend.
5. Customize her personality and relationship dynamics.
6. Add their own character description.
7. Select an interaction mode.
8. Start separate conversations.
9. Have natural text conversations with an AI model.
10. Leave and return without losing conversation history.
11. See the predefined 3D avatar.

The architecture should support future memory, voice, avatar customization, and multiple characters without requiring a complete rewrite.

**The immediate engineering objective is to build a secure, persistent, modular AI companion application with a reliable text conversation experience.**

That is the foundation on which all future myKonjo features will be built.

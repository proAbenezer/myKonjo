# Avatar model

Place a VRM file here named `konjo.vrm`.

The app loads it from `/models/konjo.vrm` and expects **VRM 0.x or 1.0**. If the
file is absent, the chat still works: the avatar stage shows a placeholder that
reports the current emotion, and nothing else changes.

## Where to get a model

Pick one whose license permits your use — that is a product decision, not a
technical one, and it is still open in `docs/architecture.md` §19. VRoid Hub and
Booth host both free and paid models; check the license terms before shipping.

## What the avatar uses

- **Expressions:** the VRM standard set (`happy`, `angry`, `sad`, `relaxed`,
  `surprised`, `blink`). A model that implements only these still animates.
- **Emotion tag:** the backend asks the model for a leading `[tag]`, strips it
  from the text, and returns it in the `done` event and in message history as
  `emotion`. Valid values are listed in
  `backend/internal/ai/emotion.go`.
- **Idle motion:** a slow sway, faster while a reply is streaming.

Nothing in the backend knows the avatar exists beyond that tag, which is the
separation required by architecture §10.4.

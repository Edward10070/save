# English Study v0.2.0

## Vocabulary

- Added a dedicated `meaning_zh` field.
- Added concise Chinese meanings for all 5,029 bundled vocabulary entries.
- Chinese meaning is shown before English learning content in the list and detail view.
- Existing v0.1 databases automatically receive missing Chinese meanings at startup.
- Learner-enriched meanings are preserved during the automatic upgrade.

## Articles

- Added one-click article copy (title and body).
- Added studied / not studied status.
- Added archive / restore actions.
- Added a dedicated Archive folder in the sidebar.
- Added permanent article deletion.
- Deletion also removes article analysis records and the bound local audio file.

## Database migration

- Added `vocabulary.meaning_zh`.
- Added `articles.archived_at`.
- Added `articles.studied_at`.
- Migrations run automatically; deleting the existing database is not required.

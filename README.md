# Nightly build

This branch holds only `.github/workflows/nightly.yml`. GitHub runs scheduled
workflows from the default branch, so this is the fork's default branch. The
code is on the other branches: `main` is upstream's, and `our-board` is
upstream's plus the changes it doesn't have yet.

Each night the workflow puts `our-board` on top of the newest commit of
upstream's `main` that passed upstream's own gate, runs lll's own tests, and
publishes a Linux amd64 build as a pre-release with the tag `board-<commit>`.
It publishes nothing when the changes no longer fit, when a test fails, or
when that commit is already published.

The run itself is always green, because a failed scheduled run sends mail to
the account's owner. The failed step inside the run shows what went wrong.

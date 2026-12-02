# Agent discovery paths

Canonical Reksicherung Agent Skills live in [`internal/skills/`](../internal/skills/).

`skills` here is a directory junction (Windows) or symlink (Unix) to
`../internal/skills` so Cursor and other agents still discover packages under
`.agents/skills` without a second copy.

After cloning on Windows without Developer Mode / elevated symlinks, recreate:

```bat
mklink /J .agents\skills internal\skills
```

On Unix:

```bash
ln -sfn ../internal/skills .agents/skills
```

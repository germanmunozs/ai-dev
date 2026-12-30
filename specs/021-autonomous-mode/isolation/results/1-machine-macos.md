# G-ISOLATION: machine

- Date: 2026-12-30T14:53:30Z
- Host: darwin/arm64
- init command: podman ["machine" "init" "--cpus" "4" "--memory" "8192" "--disk-size" "40" "--volume" "" "--update-connection=false" "ai-dev-chain"]
- provider: applehv

| Id | Status | What | Expected | Observed |
|---|---|---|---|---|
| M-01 | pass | Create the machine with an empty --volume | podman accepts the command | created in 9m30s |
| M-02 | pass | Mounts in the machine's configuration | none | 0 [] |
| M-03 | info | Does podman machine inspect list mounts? |  | false |
| M-04 | pass | Start the machine | it starts | started in 14s |
| M-05 | pass | Host file systems mounted inside the machine | none (virtiofs, 9p, nfs, fuse shares) |  |
| M-06 | pass | Host directories inside the machine | none |  |
| M-07 | pass | The other machines | unchanged | 3 before, 3 after |
| M-08 | fail | The default connection | unchanged | podman-machine-default |

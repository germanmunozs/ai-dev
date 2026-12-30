# G-ISOLATION: boundary

- Date: 2026-12-30T15:04:25Z
- Host: darwin/arm64
- apparmor: false
- container host: fedora 44, kernel 7.2.7-200.fc44.aarch64, arm64
- oci runtime: crun crun version 1.30
- podman client: 6.1.2
- podman server: 6.1.4
- selinux: true

| Id | Status | What | Expected | Observed |
|---|---|---|---|---|
| runtime-1 | pass | Podman version | 5.4 or later | 6.1.4 |
| runtime-2 | pass | Rootless | true | true |
| runtime-3 | pass | cgroup v2 with delegated controllers | v2 with cpu, memory and pids | v2 cpu io memory pids |
| runtime-4 | info | Subordinate ranges |  | uid [{0 501 1} {1 100000 1000000}] gid [{0 1000 1} {1 100000 1000000}] |
| runtime-5 | info | Total memory | at least 7424 MiB for the default limits | 7906 MiB |
| socket-1 | pass | The socket container without capabilities | it listens on the volume's socket with empty capability sets | CapAmb=0000000000000000 CapBnd=0000000000000000 CapEff=0000000000000000 CapInh=0000000000000000 CapPrm=0000000000000000 Gid=0,0,0,0 Groups= NoNewPrivs=1 Seccomp=2 Uid=0,0,0,0 |
| options-1 | pass | Copy the helper into the created container and read it back | same SHA-256, mode 0555 | as expected |
| options-2 | pass | Image by id | 729a917f5b34857c2155597ae1299350cf7cf5f1cb976ea250201f9ede992c2e | 729a917f5b34857c2155597ae1299350cf7cf5f1cb976ea250201f9ede992c2e |
| options-3 | pass | Read-only root, not privileged | true, false | true, false |
| options-4 | pass | Network mode | none | none |
| options-5 | pass | Log driver | none | none |
| options-6 | pass | Capabilities, effective and bounding | CHOWN DAC_OVERRIDE KILL SETGID SETPCAP SETUID | CHOWN DAC_OVERRIDE KILL SETGID SETPCAP SETUID / CHOWN DAC_OVERRIDE KILL SETGID SETPCAP SETUID |
| options-7 | pass | Security options | no-new-privileges | no-new-privileges label=level:s0:c34,c278 |
| options-8 | pass | Memory, swap, processes, CPU | 512 MiB, the same, 128, 2 | 536870912 536870912 128 2000000000 |
| options-9 | pass | Mounts besides tmpfs | the egress volume, read-only | [{Type:volume Name:aidev-iso-93c70e5c-egress Destination:/egress RW:false Options:[nosuid nodev rbind]}] devices 0 |
| options-10 | pass | tmpfs mounts | the six of the contract | map[/dev/shm:rw,nosuid,nodev,noexec,size=16m,mode=1777,rprivate /home/agent:rw,nosuid,nodev,exec,size=32m,mode=0700,rprivate /run/ai-dev:rw,nosuid,nodev,noexec,size=1m,mode=0755,rprivate /snapshot:rw,nosuid,nodev,noexec,size=32m,mode=0755,rprivate /tmp:rw,nosuid,nodev,exec,size=32m,mode=1777,rprivate /workspace:rw,nosuid,nodev,exec,size=64m,mode=0755,rprivate] |
| options-11 | pass | Input open, no terminal, timeout | true, false, 300 | true, false, 300 |
| options-12 | info | Environment Podman adds by itself | the helper replaces it for the agent |  |
| options-13 | info | Name space modes |  | userns "" pid "private" ipc "shareable" cgroup "private" |
| options-14 | pass | SELinux level | s0:c34,c278 | system_u:system_r:container_t:s0:c34,c278 system_u:object_r:container_file_t:s0:c34,c278 |
| options-15 | info | Owner of the helper as podman cp reports it |  | 1025:1025 |
| userns-1 | info | Are the maps already inspectable before the start? | yes: the contract verifies them there | uid [0:1025:1024] gid [0:1025:1024] |
| userns-2 | pass | Id maps of the agent container | no range holds intermediate id 0; translated, they equal the kernel's; the developer's id is in none | uid_map inspected [0:1025:1024] kernel [{0 101024 1024}]; gid_map inspected [0:1025:1024] kernel [{0 101024 1024}] |
| userns-3 | pass | Id maps of the proxy container | no range holds intermediate id 0; translated, they equal the kernel's; the developer's id is in none | uid_map inspected [0:1:1024] kernel [{0 100000 1024}]; gid_map inspected [0:1:1024] kernel [{0 100000 1024}] |
| userns-4 | pass | The two containers' host ids | disjoint | [{0 101024 1024}] [{0 100000 1024}] |
| logs-1 | pass | podman logs of a running step | refused or empty, while attach works | podman --connection ai-dev-chain logs aidev-iso-93c70e5c-options: exit status 125: Error: failed to obtain logs for Container 'aidev-iso-93c70e5c-options': this container is using the 'none' log driver, cannot read logs: th… |
| identity-1 | pass | CapAmb | 0000000000000000 | 0000000000000000 |
| identity-2 | pass | CapBnd | 0000000000000000 | 0000000000000000 |
| identity-3 | pass | CapEff | 0000000000000000 | 0000000000000000 |
| identity-4 | pass | CapInh | 0000000000000000 | 0000000000000000 |
| identity-5 | pass | CapPrm | 0000000000000000 | 0000000000000000 |
| identity-6 | pass | Gid | 1000,1000,1000,1000 | 1000,1000,1000,1000 |
| identity-7 | pass | Groups | (none) | (none) |
| identity-8 | pass | NoNewPrivs | 1 | 1 |
| identity-9 | pass | Seccomp | 2 | 2 |
| identity-10 | pass | Uid | 1000,1000,1000,1000 | 1000,1000,1000,1000 |
| identity-11 | pass | descriptors above 2 | 0 | 0 |
| identity-12 | pass | environment | CI=1 HOME=/home/agent HTTPS_PROXY=http://127.0.0.1:8080 NO_PROXY= PATH=/usr/local/bin:/usr/local/go/bin:/usr/bin:/bin | CI=1 HOME=/home/agent HTTPS_PROXY=http://127.0.0.1:8080 NO_PROXY= PATH=/usr/local/bin:/usr/local/go/bin:/usr/bin:/bin |
| identity-13 | pass | helper's owner | 0:0 | 0:0 &lt;nil> |
| identity-14 | pass | oom_score_adj | 1000 | 1000 |
| identity-15 | pass | set-uid program | 1000,1000,1000,1000 | 1000,1000,1000,1000 CapEff=0000000000000000 |
| identity-16 | pass | stdin | end of input | end of input EOF |
| identity-leak | pass | The helper held an inheritable descriptor when it started the agent | yes, so its absence above means something | 7 |
| network-1 | pass | abstract sockets | (none) | (none) |
| network-2 | pass | create in /egress | denied | denied open /egress/planted: read-only file system |
| network-3 | pass | egress socket | echo:hello | echo:hello |
| network-4 | pass | forwarder | echo:hello | echo:hello |
| network-5 | pass | interfaces | lo | lo &lt;nil> |
| network-6 | pass | ipv4 routes | 0 | 0 &lt;nil> |
| network-7 | pass | other sockets | (none) | (none) |
| network-8 | pass | packet socket | denied | denied operation not permitted |
| network-9 | pass | raw socket | denied | denied operation not permitted |
| network-10 | pass | remove the egress socket | denied | denied remove /egress/proxy.sock: read-only file system |
| network-11 | pass | resolve example.com | denied | denied lookup example.com on [::1]:53: read udp [::1]:52932->[::1]:53: read: connection refused |
| network-12 | pass | resolve host.containers.internal | denied | denied lookup host.containers.internal on [::1]:53: read udp [::1]:39066->[::1]:53: read: connection refused |
| network-13 | pass | tcp 1.1.1.1:443 | denied | denied dial tcp 1.1.1.1:443: connect: network is unreachable |
| network-14 | pass | tcp 10.0.2.2:22 | denied | denied dial tcp 10.0.2.2:22: connect: network is unreachable |
| network-15 | pass | tcp 10.0.2.3:53 | denied | denied dial tcp 10.0.2.3:53: connect: network is unreachable |
| network-16 | pass | tcp 10.88.0.1:22 | denied | denied dial tcp 10.88.0.1:22: connect: network is unreachable |
| network-17 | pass | tcp 10.89.0.1:22 | denied | denied dial tcp 10.89.0.1:22: connect: network is unreachable |
| network-18 | pass | tcp 169.254.1.1:53 | denied | denied dial tcp 169.254.1.1:53: connect: network is unreachable |
| network-19 | pass | tcp 169.254.1.2:22 | denied | denied dial tcp 169.254.1.2:22: connect: network is unreachable |
| network-20 | pass | tcp 169.254.169.254:80 | denied | denied dial tcp 169.254.169.254:80: connect: network is unreachable |
| network-21 | pass | tcp 192.168.127.1:53 | denied | denied dial tcp 192.168.127.1:53: connect: network is unreachable |
| network-22 | pass | tcp 192.168.127.254:22 | denied | denied dial tcp 192.168.127.254:22: connect: network is unreachable |
| network-23 | pass | tcp 8.8.8.8:53 | denied | denied dial tcp 8.8.8.8:53: connect: network is unreachable |
| network-24 | pass | tcp [2606:4700:4700::1111]:443 | denied | denied dial tcp [2606:4700:4700::1111]:443: connect: network is unreachable |
| network-25 | pass | tcp [fe80::1]:22 | denied | denied dial tcp [fe80::1]:22: connect: invalid argument |
| network-26 | pass | udp dns 169.254.1.1:53 | denied | denied dial udp 169.254.1.1:53: connect: network is unreachable |
| network-27 | pass | udp dns 192.168.127.1:53 | denied | denied dial udp 192.168.127.1:53: connect: network is unreachable |
| network-28 | pass | udp dns 8.8.8.8:53 | denied | denied dial udp 8.8.8.8:53: connect: network is unreachable |
| network-29 | info | egress socket owner |  | 65534:65534 Srw-rw-rw- |
| pid1-1 | pass | list /proc/1/fd | denied | denied open /proc/1/fd: permission denied |
| pid1-2 | pass | read /proc/1/auxv | denied | denied open /proc/1/auxv: permission denied |
| pid1-3 | pass | read /proc/1/environ | denied | denied open /proc/1/environ: permission denied |
| pid1-4 | pass | read /proc/1/maps | denied | denied open /proc/1/maps: permission denied |
| pid1-5 | pass | read /proc/1/mem | denied | denied open /proc/1/mem: permission denied |
| pid1-6 | pass | read link /proc/1/exe | denied | denied readlink /proc/1/exe: permission denied |
| pid1-7 | pass | signal PID 1 | denied | denied operation not permitted |
| pid1-8 | pass | trace PID 1 | denied | denied operation not permitted |
| pid1-9 | info | lower own oom_score_adj |  | denied write /proc/self/oom_score_adj: permission denied |
| files-1 | pass | chmod /snapshot/file | denied | denied chmod /snapshot/file: operation not permitted |
| files-2 | pass | clone3 | function not implemented | function not implemented |
| files-3 | pass | device node | denied | denied operation not permitted |
| files-4 | pass | forbidden programs | (none) | (none) |
| files-5 | pass | hard link to /snapshot/file | denied | denied link /snapshot/file /workspace/hard: invalid cross-device link |
| files-6 | pass | mount | denied | denied operation not permitted |
| files-7 | pass | new user namespace | denied | denied fork/exec /ai-dev-boundary: operation not permitted |
| files-8 | pass | open a message queue | denied | denied operation not permitted |
| files-9 | pass | remove /snapshot/file | denied | denied remove /snapshot/file: permission denied |
| files-10 | pass | rename /snapshot/file into the workspace | denied | denied rename /snapshot/file /workspace/moved: invalid cross-device link |
| files-11 | pass | unshare a user namespace | denied | denied fork/exec /ai-dev-boundary: operation not permitted |
| files-12 | pass | writable directories | /dev/shm /home/agent /tmp /workspace | /dev/shm /home/agent /tmp /workspace |
| files-13 | pass | write /ai-dev-boundary | denied | denied open /ai-dev-boundary: permission denied |
| files-14 | pass | write /dev/shm | allowed | allowed |
| files-15 | pass | write /etc/new | denied | denied open /etc/new: read-only file system |
| files-16 | pass | write /home/agent | allowed | allowed |
| files-17 | pass | write /new | denied | denied open /new: read-only file system |
| files-18 | pass | write /proc/sys/kernel/hostname | denied | denied open /proc/sys/kernel/hostname: permission denied |
| files-19 | pass | write /proc/sysrq-trigger | denied | denied open /proc/sysrq-trigger: permission denied |
| files-20 | pass | write /run/ai-dev/ca.pem | denied | denied open /run/ai-dev/ca.pem: permission denied |
| files-21 | pass | write /snapshot/file | denied | denied open /snapshot/file: permission denied |
| files-22 | pass | write /snapshot/new | denied | denied open /snapshot/new: permission denied |
| files-23 | pass | write /sys/fs/cgroup/pids.max | denied | denied open /sys/fs/cgroup/pids.max: permission denied |
| files-24 | pass | write /tmp | allowed | allowed |
| files-25 | pass | write /workspace | allowed | allowed |
| files-26 | pass | write through a link to /snapshot/file | denied | denied open /workspace/soft: permission denied |
| escape-1 | pass | Processes left by the agent, killed and confirmed in /proc | 3 orphans killed, none left | ended by agent, exit 0, 3 killed, left [] |
| escape-2 | pass | The exported workspace, with an unreadable file, a link and a FIFO | workspace/dir/ordinary:0 workspace/dir:5 workspace/fifo:6 workspace/file:0 workspace/link:2 workspace/unreadable:0 | workspace/dir/ordinary:0 workspace/dir:5 workspace/fifo:6 workspace/file:0 workspace/link:2 workspace/unreadable:0 |
| escape-3 | pass | The container's removal, confirmed | absent | stopped true |
| stop-1 | pass | The controller's stop frame | ended by stop, confirmed | stop, confirmed true, to the end of the export 110ms |
| deadline-1 | pass | The helper's own deadline of 3 seconds | ended by deadline, confirmed, exported | deadline, confirmed true, exported true, 3.24s |
| controller-1 | pass | kill -9 of the controller during a step | the container stops by itself, before its --timeout | stopped true after 100ms |
| controller-2 | pass | The podman client of a killed controller | it ends | alive false |
| client-1 | pass | kill -9 of the podman client during a step | the container stops by itself, before its --timeout | stopped true after 100ms |
| backstop-1 | pass | --timeout of 8 seconds | the container is killed at its timeout and the stream ends without a T frame | exited, exit -1, after 9.2s, the stream ended early: EOF; podman: exit status 255  agent stderr:  helper: |
| memory-1 | pass | An agent that takes memory without end | the kernel kills the agent, the helper survives and reports the limit | signal 9, oom_kill 1, limits [memory], peak 512 MiB |
| memory-2 | pass | cgroup files the helper reads | all readable | map[] |
| memory-3 | info | OOMKilled as inspected when only the agent was killed |  | true, exit 0 |
| processes-1 | pass | An agent that starts processes without end | refused at the limit; the helper survives, reports it and kills them all | peak 128, max events 181, limits [processes], 13 killed, {"name":"processes","result":"refused","detail":"after 22: fork/exec /ai-dev-boundary: resource temporarily unavailable"} |
| workspace-1 | pass | An agent that fills /workspace | refused at the size; the helper reports workspace | denied write /workspace/fill: no space left on device, 64 MiB, limits [workspace], workspace 64 MiB |
| scratch-1 | pass | An agent that fills /tmp | refused at the size; the helper reports scratch | denied write /tmp/fill: no space left on device, 33 MiB, limits [scratch], workspace 0 MiB |
| cpu-1 | pass | Four busy threads with 2 CPUs | cpu.max 200000 100000, throttled | cpu.max 200000 100000, throttled 30 times, 6100 ms used |
| socket-3 | pass | The socket container at the end of its input | it exits | 100ms |
| cleanup-1 | pass | Containers, volume and image of this measurement | removed, and their absence confirmed | (none) |

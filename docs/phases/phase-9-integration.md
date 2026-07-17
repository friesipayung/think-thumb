# Phase 9: Integration & Polish

> End-to-end testing, performance tuning, documentation, release prep.

## Goals

- All components work together on real hardware
- Boot-to-chat in under 30 seconds
- Documentation complete
- First release (v0.1.0)

## Tasks

### 9.1 Integration Testing

- [ ] Boot flow: ISO → login → agent chat → tool execution
- [ ] WiFi: connect → verify internet → model download
- [ ] File manager: navigate → preview image → add to agent
- [ ] Agent: chat → tool call (bash) → file edit → verify
- [ ] Persistence: reboot → verify data survives
- [ ] Multi-hardware: test on at least 3 different machines

### 9.2 Performance

- [ ] Boot time optimization (target: <30s on USB 3.0)
- [ ] TUI responsiveness (no lag on input)
- [ ] Memory usage monitoring (stay under 1GB without model)
- [ ] Model loading time (target: <10s for QAT)
- [ ] Streaming latency (target: first token <2s)

### 9.3 Error Handling

- [ ] Graceful degradation when no GPU
- [ ] Model not found → download prompt or offline notice
- [ ] Network unavailable → offline mode
- [ ] USB slow → show loading indicators
- [ ] Ollama crash → auto-restart

### 9.4 Documentation

- [ ] README.md — project overview, quickstart, screenshots
- [ ] INSTALL.md — how to create USB drive
- [ ] USAGE.md — TUI guide, slash commands, keybindings
- [ ] CONTRIBUTING.md — development setup, architecture overview
- [ ] CHANGELOG.md — version history

### 9.5 Release Prep

- [ ] Tag v0.1.0
- [ ] GoReleaser: build binaries for linux/amd64 + arm64
- [ ] GitHub Release with ISO + installer binary
- [ ] Release notes

### 9.6 Known Limitations (v0.1.0)

Document these for first release:

- Only x86_64 architecture
- No ARM support yet
- GPU: NVIDIA (nouveau/proprietary) and AMD (mesa) only
- No Intel discrete GPU support
- WiFi: NetworkManager only (no iwd/wpa_supplicant direct)
- Terminal must support sixel or kitty for image preview
- Single user (no multi-user)

## Acceptance Criteria

- Boot-to-chat works on 3+ real machines
- All slash commands functional
- File preview works for all supported types
- No crashes during 1-hour continuous use
- Documentation complete
- v0.1.0 release published

## Dependencies

- All previous phases

## Estimated Effort

~5-7 days

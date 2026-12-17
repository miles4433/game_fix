# game_fix

A collection of small single-player game fixes, organized by game.

[中文版](README.zh-CN.md)

## Red Dead Redemption 2

Folder: `rdr2/`

Nexus page: [Periodic 5-Second Stutter Fix](https://www.nexusmods.com/reddeadredemption2/mods/12327)

### Problem: periodic stutter every 5 seconds

The game stutters once every 4-5 seconds. It goes away as soon as the network is disconnected.

The game queries the network state synchronously every 5 seconds. On Windows 11 that call flushes to disk synchronously (about 70 ms) on the main thread.

Fix steps:

1. Download the zip from [releases](https://github.com/miles4433/game_fix/releases) and extract `fix_lag_every_5s_net_offline.asi`
2. Put `fix_lag_every_5s_net_offline.asi` in the game root directory, where `RDR2.exe` is
3. Download [Ultimate ASI Loader](https://github.com/ThirteenAG/Ultimate-ASI-Loader/) and put it in the game directory
4. Download `InputLagTempFix.asi` ([Nexus](https://www.nexusmods.com/reddeadredemption2/mods/4490)) and put it in the game directory
5. Launch the game, play single-player, and check the stutter is gone
6. To restore online play, delete or rename `fix_lag_every_5s_net_offline.asi`

See the report in `docs/` for the investigation.

## Notes

Build artifacts are not committed. Each folder's `AGENTS.md` is its map.

## Build dependencies

| Dependency | Description |
|---|---|
| MSVC | C++ compiler, xmake finds the installed version automatically |
| Windows SDK | Windows headers and libraries, xmake finds the installed version automatically |
| go | Runs the build entry point, minimum version in `go.work` |
| xmake | Build system, common settings in the root `xmake.lua` |

From the repository root, run `go run ./go/build rdr2` to build and deploy through the `rdr2/game_path` symlink.

# rdr2 地图

《荒野大镖客：救赎 2》（Steam 版）单机修复。

## 目录

1. `fix_lag_every_5s_net_offline/` 插件 `fix_lag_every_5s_net_offline.asi` 的源码 `main.cpp` 和编译配置 `xmake.lua`。插件拦截 wininet.dll 的联网状态查询并直接返回离线，消除每 5 秒同步刷盘一次的 70ms 卡顿，已验证有效。细节见 `docs/` 中的调查报告
2. `game_path` 软链，指向游戏安装目录，本地建、被 git 忽略。没有这个软链时只编译不部署
3. `docs/` 调查报告 `RDR2_5秒周期卡顿调查报告.md`

## 命令

在仓库根目录执行：

1. `go run ./go/build rdr2` 编译本游戏全部插件，有 `game_path` 软链则自动部署进游戏目录
2. `go run ./go/build rdr2 fix_lag_every_5s_net_offline` 只编译一个插件
3. `go run ./go/build pack` 编译全部并打包到 `tmp/dist/`，附带哈希清单

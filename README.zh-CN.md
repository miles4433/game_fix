# game_fix

收集多个游戏单机修复插件的小仓库，按游戏分类。

## 《荒野大镖客：救赎 2》

文件夹：`rdr2/`

Nexus 页面：[Periodic 5-Second Stutter Fix](https://www.nexusmods.com/reddeadredemption2/mods/12327)

### 问题：每 5 秒周期卡顿

每隔 4~5 秒顿挫一次，断网后立刻消失。

游戏每 5 秒同步查网络状态，该接口在 Windows 11 下每次同步刷盘约 70ms，卡在主线程上。

修复步骤：

1. 从[发布页](https://github.com/miles4433/game_fix/releases)下载压缩包，解压出 fix_lag_every_5s_net_offline.asi
2. 把 fix_lag_every_5s_net_offline.asi 放进游戏根目录，RDR2.exe 所在目录
3. 下载 [Ultimate ASI Loader](https://github.com/ThirteenAG/Ultimate-ASI-Loader/)，放进游戏目录
4. 下载 InputLagTempFix.asi（[Nexus](https://www.nexusmods.com/reddeadredemption2/mods/4490)），放进游戏目录
5. 启动游戏，单机游玩验证卡顿消失
6. 要恢复联网，删掉或改名 fix_lag_every_5s_net_offline.asi

调查过程见 `docs/` 里的报告。

## 说明

编译产物不进仓库。各文件夹的 `AGENTS.md` 是地图。

## 编译依赖

| 依赖 | 说明 |
|---|---|
| MSVC | C++ 编译器，xmake 自动找本机已装版本 |
| Windows SDK | Windows 头文件和库，xmake 自动找本机已装版本 |
| go | 跑构建入口，最低版本见 `go.work` |
| xmake | 构建系统，统一条件在根 `xmake.lua` |

在仓库根目录执行 `go run ./go/build rdr2` 编译，并通过 `rdr2/game_path` 软链自动部署。

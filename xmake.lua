-- 全仓一个工程。全员相同的编译条件写在这里；各插件的 lua 只写自己的文件和依赖。
set_project("game_fix")
set_plat("windows")
set_arch("x64")
set_languages("c++20")
set_toolchains("msvc")
add_cxflags("/utf-8", {force = true})

-- 引入所有插件：<游戏>/<插件>/xmake.lua，新增插件不用改根文件
includes("*/*/xmake.lua")

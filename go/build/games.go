package main

// 一个插件一行：Dir 是插件目录名，Target 是 xmake 里的 target 名，Artifact 是编译产物名。
// 新增插件时要和 xmake.lua 保持一致。游戏目录不写在这里，靠 <游戏>/game_path 软链。
type Plugin struct {
	Dir      string
	Target   string
	Artifact string
}

type Game struct {
	Key     string
	Exe     string
	Plugins []Plugin
}

var games = []Game{
	{Key: "rdr2", Exe: "RDR2.exe", Plugins: []Plugin{
		{Dir: "fix_lag_every_5s_net_offline", Target: "fix_lag_every_5s_net_offline", Artifact: "fix_lag_every_5s_net_offline.asi"},
	}},
}

func gameByKey(key string) *Game {
	for i := range games {
		if games[i].Key == key {
			return &games[i]
		}
	}
	return nil
}

func (g *Game) pluginByName(name string) *Plugin {
	for i := range g.Plugins {
		if g.Plugins[i].Dir == name || g.Plugins[i].Target == name {
			return &g.Plugins[i]
		}
	}
	return nil
}

func gameKeys() string {
	var keys []string
	for _, g := range games {
		keys = append(keys, g.Key)
	}
	s := ""
	for i, k := range keys {
		if i > 0 {
			s += ", "
		}
		s += k
	}
	return s
}

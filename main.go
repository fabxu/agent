package main

import (
	"context"
	"fmt"
	"github.com/fabxu/agent/internal/agent"
	"github.com/fabxu/agent/internal/lib/constant"
	cmclient "github.com/fabxu/lib/client"
	cmredis "github.com/fabxu/lib/client/redis"
	cmsql "github.com/fabxu/lib/client/sqldb"
	cmconfig "github.com/fabxu/lib/config"
	cmlog "github.com/fabxu/log"
	"io/ioutil"
	"os"
	"path/filepath"
)

var secretEnvMap = map[string]string{
	"mysql-addr":     "MYSQL_ADDRESS",
	"mysql-password": "MYSQL_PASSWORD",
	"mysql-username": "MYSQL_USERNAME",
	"redis-addr":     "REDIS_ADDRESS",
	"redis-password": "REDIS_PASSWORD",
}

func setSecretEnv(ctx context.Context) {
	logger := cmlog.Extract(ctx)
	for path, env := range secretEnvMap {
		secretPath := fmt.Sprintf("/data/%s", path)
		data, err := ioutil.ReadFile(secretPath)
		if err != nil {
			logger.Errorf("无法读取文件,%s: %v", path, err)
			os.Exit(1)
		}
		// 去掉内容空格
		secretAddr := string(data)
		secretAddr = os.ExpandEnv(secretAddr)

		// 设置环境变量 MYSQL_ADDRESS
		err = os.Setenv(env, secretAddr)
		if err != nil {
			logger.Errorf("无法设置环境变量,%s: %v", env, err)
			os.Exit(1)
		}
	}
}

func initialize() {
	ctx := context.Background()
	logger := cmlog.Extract(ctx)

	setSecretEnv(ctx)
	//cfgPath := fmt.Sprintf("D:\\aigc_dev\\kaiwu-agent\\conf\\config.yaml")
	cfgPath := filepath.Join("conf", "config.yaml")
	if err := cmconfig.Load(cfgPath); err != nil {
		logger.Panic(err)
	}

	sqldbCfg := cmsql.Config{}
	if err := cmconfig.Global().UnmarshalKey(constant.CfgSQLDB, &sqldbCfg); err != nil {
		logger.Panic(err)
	}
	cmclient.SQLDB.Global(ctx, sqldbCfg)

	// 初始化redis
	redisCfg := cmredis.Config{}
	if err := cmconfig.Global().UnmarshalKey(constant.CfgRedis, &redisCfg); err != nil {
		logger.Panic(err)
	}
	redisCfg.Single.DB = constant.CfgRedisDB
	redisCfg.Type = constant.CfgRedisType

	cmclient.Redis.Global(ctx, redisCfg)
}

func main() {
	initialize()
	if err := agent.Run(); err != nil {
		panic(err)
	}
}

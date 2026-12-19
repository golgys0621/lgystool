package db

import (
	"fmt"
	"log"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"

	oracle "github.com/godoes/gorm-oracle"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

var GoToolDBMap = make(map[string]*gorm.DB)

// buildURLDSN 构造 URL 形式的 DSN，用户名/密码中的 @ # 等特殊字符由 url.UserPassword 转义，
// 避免驱动按 URL 解析时把密码截断或把主机误判为空。
func buildURLDSN(scheme, user, password, hostPort, path string, query url.Values) string {
	u := &url.URL{
		Scheme:   scheme,
		User:     url.UserPassword(user, password),
		Host:     hostPort,
		Path:     path,
		RawQuery: query.Encode(),
	}
	return u.String()
}

// 初始化数据库连接池
func Start(dbConfigs map[string]map[string]string) {
	// 遍历数据库配置初始化连接池
	for k, conf := range dbConfigs {
		// 日志级别
		var loggerType logger.LogLevel
		if conf["RunMode"] == "dev" {
			loggerType = logger.Info
		} else {
			loggerType = logger.Silent
		}
		// 配置文件
		options := &gorm.Config{
			// 开启事务保证数据一致性
			SkipDefaultTransaction: false,
			// 日志
			Logger: logger.Default.LogMode(loggerType),
			// 命名策略
			NamingStrategy: schema.NamingStrategy{
				// 表前缀
				TablePrefix: conf["TablePrefix"],
				// 单数表名称
				SingularTable: true,
			},
			// 建表时候是否忽略外键
			DisableForeignKeyConstraintWhenMigrating: true,
		}
		// 创建连接池
		var DSN string = ""
		var gdb *gorm.DB
		var err error
		switch conf["DBType"] {
		// MySQL
		case "MySQL":
			if conf["RunMode"] == "dev" {
				DSN = conf["UsernameDev"] + ":" +
					conf["PasswordDev"] + "@" +
					"tcp(" + conf["HostDev"] + ":" + conf["Port"] + ")/" +
					conf["DatabaseName"] + "?charset=" +
					conf["Charset"] + "&parseTime=True&loc=Local"
			} else {
				DSN = conf["Username"] + ":" +
					conf["Password"] + "@" +
					"tcp(" + conf["Host"] + ":" + conf["Port"] + ")/" +
					conf["DatabaseName"] + "?charset=" +
					conf["Charset"] + "&parseTime=True&loc=Local"
			}
			gdb, err = gorm.Open(mysql.Open(DSN), options)
			if err != nil {
				log.Println("✘ MySQL连接库连接池 : " + k + " 初始化失败 ( " + err.Error() + " )")
			} else {
				log.Println("✔ MySQL连接库连接池 : " + k + " 初始化成功 ")
			}
		// MSSQL
		case "MSSQL":
			var user, password, host string
			if conf["RunMode"] == "dev" {
				user, password, host = conf["UsernameDev"], conf["PasswordDev"], conf["HostDev"]
			} else {
				user, password, host = conf["Username"], conf["Password"], conf["Host"]
			}
			DSN = buildURLDSN("sqlserver", user, password,
				net.JoinHostPort(host, conf["Port"]), "",
				url.Values{
					"database":               {conf["DatabaseName"]},
					"encrypt":                {"disable"},
					"trustservercertificate": {"true"},
				})
			gdb, err = gorm.Open(sqlserver.Open(DSN), options)
			if err != nil {
				log.Println("✘ MSSQL连接库连接池 : " + k + " 初始化失败 ( " + err.Error() + " )")
			} else {
				log.Println("✔ MSSQL连接库连接池 : " + k + " 初始化成功 ")
			}
		// PostgreSQL
		case "PostgreSQL":
			if conf["RunMode"] == "dev" {
				DSN = "host=" + conf["HostDev"] + " user=" + conf["UsernameDev"] + " password=" + conf["PasswordDev"] + " dbname=" + conf["DatabaseName"] + " port=" + conf["Port"] + " sslmode=disable"
			} else {
				DSN = "host=" + conf["Host"] + " user=" + conf["Username"] + " password=" + conf["Password"] + " dbname=" + conf["DatabaseName"] + " port=" + conf["Port"] + " sslmode=disable"
			}
			gdb, err = gorm.Open(postgres.Open(DSN), options)
			if err != nil {
				log.Println("✘ PostgreSQL连接库连接池 : " + k + " 初始化失败 ( " + err.Error() + " )")
			} else {
				log.Println("✔ PostgreSQL连接库连接池 : " + k + " 初始化成功 ")
			}
		// SQLite
		case "SQLite":
			DSN = conf["DatabaseName"]
			gdb, err = gorm.Open(sqlite.Open(DSN), options)
			if err != nil {
				log.Println("✘ SQLite连接库连接池 : " + k + " 初始化失败 ( " + err.Error() + " )")
			} else {
				log.Println("✔ SQLite连接库连接池 : " + k + " 初始化成功 ")
			}
		// Oracle (基于 go-ora，纯 Go 实现，无需安装 Oracle Instant Client)
		case "Oracle":
			var user, password, host, service string
			if conf["RunMode"] == "dev" {
				user, password, host = conf["UsernameDev"], conf["PasswordDev"], conf["HostDev"]
			} else {
				user, password, host = conf["Username"], conf["Password"], conf["Host"]
			}
			service = conf["DatabaseName"]
			port, _ := strconv.Atoi(conf["Port"])
			if port <= 0 {
				port = 1521 // Oracle 默认端口
			}
			// 使用 go-ora 的 URL 格式；密码中的 @ # 等字符需转义，否则同样会被 URL 解析截断
			DSN = buildURLDSN("oracle", user, password,
				net.JoinHostPort(host, strconv.Itoa(port)), "/"+service, nil)
			gdb, err = gorm.Open(oracle.Open(DSN), options)
			if err != nil {
				log.Println("✘ Oracle连接库连接池 : " + k + " 初始化失败 ( " + err.Error() + " )")
			} else {
				log.Println("✔ Oracle连接库连接池 : " + k + " 初始化成功 ")
			}
		}
		// 连接失败或未知数据库类型时，不保留不可用的连接池，避免后续 Init 拿到坏连接
		if err != nil || gdb == nil {
			if gdb != nil {
				if sqlDB, dbErr := gdb.DB(); dbErr == nil && sqlDB != nil {
					_ = sqlDB.Close()
				}
			}
			delete(GoToolDBMap, k)
			continue
		}
		GoToolDBMap[k] = gdb
		// 获取基础数据库操作接口
		sqlDB, dbErr := gdb.DB()
		if dbErr != nil || sqlDB == nil {
			delete(GoToolDBMap, k)
			continue
		}
		//设置数据库连接池参数
		// 最大连接数
		MaxOpenConns, err := strconv.Atoi(conf["MaxOpenConns"])
		if err != nil || MaxOpenConns <= 0 {
			MaxOpenConns = 10 // 默认值
		}
		sqlDB.SetMaxOpenConns(MaxOpenConns)
		// 最大空闲连接数
		MaxIdleConns, err := strconv.Atoi(conf["MaxIdleConns"])
		if err != nil || MaxIdleConns <= 0 {
			MaxIdleConns = 5 // 默认值
		}
		sqlDB.SetMaxIdleConns(MaxIdleConns)
		// 最大连接时间
		MaxLifetime, err := strconv.Atoi(conf["MaxLifetime"])
		if err != nil || MaxLifetime <= 0 {
			MaxLifetime = 3600 // 默认值（秒）
		}
		sqlDB.SetConnMaxLifetime(time.Duration(MaxLifetime) * time.Second)
		// 连接最大空闲时间
		MaxIdleTime, err := strconv.Atoi(conf["MaxIdleTime"])
		if err != nil || MaxIdleTime <= 0 {
			MaxIdleTime = 600 // 默认值（秒）
		}
		sqlDB.SetConnMaxIdleTime(time.Duration(MaxIdleTime) * time.Second)
	}
}

// 获取数据库操作对象
func Init(configName ...string) *gorm.DB {
	if len(configName) < 1 {
		configName = append(configName, "DB")
	}
	gormDB, ok := GoToolDBMap[configName[0]]
	if ok {
		return gormDB
	}
	panic("✘ 数据库连接池 [ " + configName[0] + " ] 初始化失败")
}

// 将 map 对象转换为 sql 条件
func MapToWhere(mapData map[string][]any) (string, []any) {
	var whereSql = make([]string, 0)
	var whereVal = make([]any, 0)
	for k, item := range mapData {
		whereSql = append(whereSql, fmt.Sprintf("%v %v %v ?", item[0], k, item[1]))
		whereVal = append(whereVal, item[2])
	}
	return strings.Join(whereSql, " "), whereVal
}

// 获取连接池状态
func GetPoolStatus(configName ...string) map[string]int {
	if len(configName) < 1 {
		configName = append(configName, "DB")
	}
	gormDB, ok := GoToolDBMap[configName[0]]
	if !ok {
		return nil
	}
	sqlDB, _ := gormDB.DB()
	stats := sqlDB.Stats()
	return map[string]int{
		"OpenConnections":   stats.OpenConnections,
		"InUse":             stats.InUse,
		"Idle":              stats.Idle,
		"WaitCount":         int(stats.WaitCount),
		"WaitDuration":      int(stats.WaitDuration.Seconds()),
		"MaxIdleClosed":     int(stats.MaxIdleClosed),
		"MaxLifetimeClosed": int(stats.MaxLifetimeClosed),
	}
}

// 关闭指定数据库连接池
func Close(configName ...string) {
	if len(configName) < 1 {
		// 关闭所有连接池
		for k, db := range GoToolDBMap {
			sqlDB, _ := db.DB()
			if sqlDB != nil {
				sqlDB.Close()
				log.Println("✔ 连接库连接池 : " + k + " 已关闭")
			}
		}
		GoToolDBMap = make(map[string]*gorm.DB)
	} else {
		// 关闭指定连接池
		if db, ok := GoToolDBMap[configName[0]]; ok {
			sqlDB, _ := db.DB()
			if sqlDB != nil {
				sqlDB.Close()
				log.Println("✔ 连接库连接池 : " + configName[0] + " 已关闭")
			}
			delete(GoToolDBMap, configName[0])
		}
	}
}

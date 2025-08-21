package helper

import (
	"context"
	"encoding/json"
	"fmt"
	cmclient "github.com/fabxu/lib/client"
	"github.com/go-redis/redis/v8"
	"strings"
	"time"
)

type Task struct {
	Scenario string `json:"scenario"`
	TaskID   string `json:"task_id"`
}

func ListenForStreamMessages(ctx context.Context, stream, group, consumer string, count int32) ([]*Task, error) {
	var tasks []*Task

	// 组不存在就创建
	err := cmclient.Redis.XGroupCreateMkStream(ctx, stream, group, "$").Err()
	if err != nil && !strings.Contains(err.Error(), "BUSYGROUP") {
		return nil, fmt.Errorf("创建消费者组失败: %w", err)
	}

	streamArgs := &redis.XReadGroupArgs{
		Group:    group,
		Consumer: consumer,
		Streams:  []string{stream, ">"}, // ">" 表示只读取未处理的消息
		Count:    int64(count),
		Block:    1 * time.Second,
	}
	results, err := cmclient.Redis.XReadGroup(ctx, streamArgs).Result()

	if err != nil {
		if err == redis.Nil {
			// 超时，无消息（正常情况）
			return nil, nil
		}
		return nil, err
	}

	for _, result := range results {
		for _, msg := range result.Messages {
			fmt.Printf("收到消息 ID: %s, 数据: %v\n", msg.ID, msg.Values)

			payloadStr, ok := msg.Values["payload"].(string)
			if !ok {
				fmt.Printf("消息缺少 payload 或格式错误: %v\n", msg.Values)
				continue
			}

			receivedMsg := &Task{}
			err := json.Unmarshal([]byte(payloadStr), receivedMsg)
			if err != nil {
				fmt.Printf("反序列化失败: %v\n", err)
				continue
			}

			// 手动ack
			cmclient.Redis.XAck(ctx, stream, group, msg.ID)

			tasks = append(tasks, receivedMsg)
		}
	}

	return tasks, nil
}

func PushStreamMessages(ctx context.Context) error {
	msg := Task{
		Scenario: "recommend",
		TaskID:   "123456789",
	}

	// 将结构体序列化为 JSON 字符串
	jsonData, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化失败: %w", err)
	}

	// 使用 XADD 发送消息
	err = cmclient.Redis.XAdd(ctx, &redis.XAddArgs{
		Stream: "job_stream", // Stream 名称
		Values: map[string]interface{}{
			"event_type": "job_submit",     // 可选：事件类型
			"payload":    string(jsonData), // 主要数据用 JSON 传递
		},
	}).Err()

	if err != nil {
		return fmt.Errorf("发送消息失败: %w", err)
	}

	fmt.Printf("已发送任务: %+v\n", msg)
	return nil
}

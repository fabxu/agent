# agent

## 1、描述

此项目用于aigc任务生成架构，server负责外部交互并分发任务，agent 负责执行任务并更新状态。agent 需要部署在显卡集群。

## 2、方案设计
### 2.1、任务分发
task分发依赖消息队列，此处使用redis stream。
agent 根据自身空闲worker定时拉取任务，异步执行任务

### 2.2、任务取消
取消task机制是利用redis 广播功能，每个agent 独立分组消费stream。
agent 查询待取消任务是否正在自身执行，发送sigterm 信号取消子进程。

### 2.3、执行pipiline
项目支持shell python算法和sdk 两种pipiline执行，算法执行日志标准输出上传到云端。

### 2.4、任务状态异步更新
通过channel 管道将任务执行过程通知到db处理协程，及时更新任务进度。


## 3、代码实现

### 3.1、核心逻辑

```
type Watcher struct {
	*baseService
	IdleNum   atomic.Int32
	eventChan chan *helper.StatusEvent
	workers   map[string]*worker.Worker
	workersMu sync.Mutex
}

```
1. baseService 
   db 服务，以更新状态、生成物地址为主
2. IdleNum  
   设定每个agent 并发能力，通过IdleNum 数量判断是否需要拉任务以及拉多少任务
3. eventChan
   watcher 和 worker 都有eventChan，负责db更新等交互
4. workers
   watcher会管理所有的worker，并通过此map判断需要cancel的任务是否正在自身执行


```
type Worker struct {
	*helper.Task
	WorkDir    string
	eventChan  <-chan *helper.StatusEvent
	logger     *slog.Logger
	execCancel context.CancelFunc
}

```

1. helper.Task
   task参数，taskID、scenario...
2. WorkDir  
   shell 型任务执行任务目录
3. eventChan
   负责db更新等交互
4. execCancel
   取消执行函数，execCtx, execCancel := context.WithCancel(ctx)，将execCtx 传入执行cmd



package role

import (
	"fmt"
	"log"
	"net"
	"net/rpc"
	"paxos/common"
)

type MyLearner struct {
	common.Learner
}

// 启动rpc服务，和之前的逻辑基本一样吧，，，没啥好说
func (l *MyLearner) Server(id int) {
	rpcs := rpc.NewServer()
	rpcs.Register(l)
	addr := fmt.Sprintf(":%d", id)
	lst, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal("listen error:", err)
	}
	l.Lst = lst

	go func() {
		for {
			connect, err := l.Lst.Accept()
			if err != nil {
				continue
			}
			go rpcs.ServeConn(connect)
		}
	}()
}

// 还是初始化并创建实例
func NewLearner(id int, acceptorID []int) *MyLearner {
	learner := &MyLearner{
		common.Learner{
			ID:              id,
			AcceptedMessage: make(map[int]common.MsgArgs),
		},
	}

	for _, ID := range acceptorID {
		learner.AcceptedMessage[ID] = common.MsgArgs{
			ID:    0,
			Value: nil,
		}
	}
	learner.Server(id)
	return learner
}

// 处理收到的来自acceptor的学习请求
func (l *MyLearner) Learn(args *common.MsgArgs, reply *common.MsgReply) error {
	//获取之前从节点接受的消息
	ac := l.AcceptedMessage[args.From]
	//只接受更大的消息了～
	if ac.ID < args.ID {
		//更新
		l.AcceptedMessage[args.From] = *args
		reply.OK = true
	} else {
		reply.OK = false
	}
	return nil

}

// 确定选中的值，当一个值获得多数选票就是最终选择
func (l *MyLearner) Chosen() any {
	//每个提案被接受次数
	acceptCount := make(map[int]int)
	//提案对应的消息
	acceptMsg := make(map[int]common.MsgArgs)

	for _, ac := range l.AcceptedMessage {
		//忽略空消息
		if ac.ID != 0 {
			acceptCount[ac.ID]++
			acceptMsg[ac.ID] = ac
		}
	}

	//依旧检查多数，没什么好说的
	for index, count := range acceptCount {
		if count >= (len(l.AcceptedMessage)/2 + 1) {
			return acceptMsg[index].Value
		}
	}
	return nil
}

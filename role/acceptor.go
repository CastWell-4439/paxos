package role

import (
	"fmt"
	"log"
	"net"
	"net/rpc"
	"paxos/common"
)

type MyAcceptor struct {
	common.Acceptor
}

// 启动acceptor的RPC服务器
func (ac *MyAcceptor) Server() {
	rpcs := rpc.NewServer()
	rpcs.Register(ac)                 //注册一个RPC服务的实例
	addr := fmt.Sprintf(":%d", ac.ID) //监听地址
	lst, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal("listen error:", err)
	}
	ac.Lst = lst
	//goroutine处理客户端连接
	go func() {
		for {
			connect, err := ac.Lst.Accept()
			if err != nil {
				continue //错误时重新连接
			}
			go rpcs.ServeConn(connect)
			//每个连接都开一个单独的goroutine
		}
	}()
}

// 创建并且初始化一个acceptor
func NewAcceptor(id int, learners []int) *MyAcceptor {
	acceptor := &MyAcceptor{
		Acceptor: common.Acceptor{
			ID:       id,
			Learners: learners,
		},
	}
	acceptor.Server()
	return acceptor
}

func (ac *MyAcceptor) First(args *common.MsgArgs, reply *common.MsgReply) {
	if args.ID > ac.MinProposal {
		ac.MinProposal = args.ID         //更新最小承诺号
		reply.Number = ac.AcceptorNumber //返回之前接受的信息
		reply.Value = ac.AcceptorValue
		reply.OK = true
	} else {
		reply.OK = false //不是我喜欢的提案，直接拒绝
	}
}

func (ac *MyAcceptor) Second(args *common.MsgArgs, reply *common.MsgReply) {
	if args.ID >= ac.MinProposal {
		ac.MinProposal = args.ID
		//记录接受提案信息
		ac.AcceptorNumber = args.ID
		ac.AcceptorValue = args.Value
		reply.OK = true

		//转发接受的提案给learner
		for _, id := range ac.Learners {
			go func(learner int) {
				addr := fmt.Sprintf("127.0.0.1:%d", learner)
				args.From = ac.ID
				args.To = learner
				res := new(common.MsgReply)
				ok := common.Call(addr, "Learner.Learn", args, res)
				if !ok {
					return
				}
			}(id)
		}
	} else {
		reply.OK = false
	}

}

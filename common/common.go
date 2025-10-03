package common

import (
	"net"
	"net/rpc"
)

//这里需要把proposer,accepter,learner定义了

type MsgArgs struct {
	ID    int //提案编号
	Value any //提案值
	From  int //发送者的id
	To    int //接受者的id
}

type MsgReply struct {
	OK     bool
	Number int
	Value  any
	//同上
}

type Propser struct {
	ID        int   //服务器
	Round     int   //第几轮协商
	Number    int   //提案编号
	Acceptors []int //acceptor id
}

type Acceptor struct {
	ID             int   //服务器
	MinProposal    int   //已承诺的提案编号
	AcceptorNumber int   //已接受的提案编号
	AcceptorValue  any   //已接受的提案值
	Learners       []int //learner列表
	Lst            net.Listener
}

type Learner struct {
	ID              int //learner的id
	AcceptedMessage map[int]MsgArgs
	Lst             net.Listener
}

func Call(link string, name string, args any, reply any) bool {
	c, err := rpc.Dial("tcp", link)
	if err != nil {
		return false
	}
	defer c.Close()
	err = c.Call(name, args, reply)
	if err != nil {
		return false
	}
	return true
}

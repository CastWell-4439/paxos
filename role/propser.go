package role

import (
	"fmt"
	"paxos/common"
)

type MyPropser struct {
	common.Propser
}

// 执行决议过程，v为初始决议值，如果成功返回确定值，否则返回nil
func (p *MyPropser) Propose(v any) any {
	p.Round++ //提议轮次递增
	//计算唯一提议编号
	p.Number = (p.Round<<16 | p.ID)

	//一阶段
	preCount := 0  //接受的准备响应数量
	maxNumber := 0 //遇到最大的提议编号

	//广播给所有acceptor
	for _, id := range p.Acceptors {
		args := common.MsgArgs{
			ID:   p.Number,
			From: p.ID,
			To:   id,
		}
		reply := new(common.MsgReply)
		//RPC调用这一块
		flag := common.Call(fmt.Sprintf("127.0.0.1:%d", id), "Acceptor.First", args, reply)
		if !flag {
			continue //调用失败就下一个
		}

		//响应处理
		if reply.OK {
			preCount++ //成功接受准备请求
			if reply.Number > maxNumber {
				maxNumber = reply.Number //确保提议值为最新值
				v = reply.Value          //用已接受的值代替初始提议值
			}
		}

		//必须得到至少一半选票
		if preCount == (len(p.Acceptors)/2 + 1) {
			break
		}

	}

	//到二阶段，也就是接受阶段
	acceptCount := 0 //接受批准响应的数量
	//要获得多数选票
	if preCount >= (len(p.Acceptors)/2 + 1) {
		//继续广播
		for _, id := range p.Acceptors {
			args := common.MsgArgs{
				ID:    p.Number,
				Value: v,
				From:  p.ID,
				To:    id,
			}
			reply := new(common.MsgReply)
			//这里和上面都一样
			ok := common.Call(fmt.Sprintf("127.0.0.1:%d", id), "Acceptor.Second", args, reply)
			if !ok {
				continue
			}

			if reply.OK {
				acceptCount++
			}

		}
	}
	//检查是否得到了一半以上票
	if acceptCount == (len(p.Acceptors)/2 + 1) {
		return v
	}
	return nil
}

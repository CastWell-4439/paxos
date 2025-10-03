package main

import (
	"fmt"
	"paxos/common"
	"paxos/role"
	"time"
)

func main() {
	// 配置节点ID（使用端口号作为唯一标识）
	acceptorIDs := []int{8001, 8002, 8003} // 3个acceptor
	proposerID := 7001                     // 1个proposer
	learnerID := 9001                      // 1个learner

	// 关闭
	defer func() {
		fmt.Println("exit")
	}()

	// 启动learner
	learner := role.NewLearner(learnerID, acceptorIDs)
	fmt.Printf("start learner，ID: %d\n", learnerID)
	defer func() {
		if learner.Lst != nil {
			learner.Lst.Close()
		}
	}()

	// 等待服务启动
	time.Sleep(100 * time.Millisecond)

	// 启动acceptor
	acceptors := make([]*role.MyAcceptor, len(acceptorIDs))
	for i, id := range acceptorIDs {
		acceptors[i] = role.NewAcceptor(id, []int{learnerID})
		fmt.Printf("start acceptor，ID: %d\n", id)
		defer func(acceptor *role.MyAcceptor) {
			if acceptor.Lst != nil {
				acceptor.Lst.Close()
			}
		}(acceptors[i])
	}

	time.Sleep(100 * time.Millisecond)

	// 3. 启动proposer
	proposer := &role.MyPropser{
		common.Propser{
			ID:        proposerID,
			Acceptors: acceptorIDs,
		},
	}
	fmt.Printf("start proposer，ID: %d\n", proposerID)

	// 发起提案
	proposedValue := "hello paxos"
	fmt.Printf("Initiate a proposal，value: %v\n", proposedValue)
	result := proposer.Propose(proposedValue)

	if result != nil {
		fmt.Printf("successful,value：: %v\n", result)
	} else {
		fmt.Println("failure")
		return
	}

	// 等待同步
	time.Sleep(500 * time.Millisecond)

	// 确认最终决议
	chosenValue := learner.Chosen()
	if chosenValue != nil {
		fmt.Printf("make sure the proposal: %v\n", chosenValue)
	} else {
		fmt.Println("lack of vote")
	}

	// 保持程序运行，方便观察
	fmt.Println("touch ctrl+c to exit")
	select {}
}

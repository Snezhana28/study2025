package main

import (
	"fmt"
	"sort"
	"sync"
)

//func RunPipeline(cmds ...cmd) {
//
//}
//
//func SelectUsers(in, out chan interface{}) {
//	// 	in - string
//	// 	out - User
//}
//
//func SelectMessages(in, out chan interface{}) {
//	// 	in - User
//	// 	out - MsgID
//}
//
//func CheckSpam(in, out chan interface{}) {
//	// in - MsgID
//	// out - MsgData
//}
//
//func CombineResults(in, out chan interface{}) {
//	// in - MsgData
//	// out - string
//}

func RunPipeline(cmds ...cmd) {
	var wg sync.WaitGroup

	var in chan interface{}
	for _, c := range cmds {
		out := make(chan interface{}, 100)
		wg.Add(1)
		go func(c cmd, in, out chan interface{}) {
			defer wg.Done()
			c(in, out)
			close(out)
		}(c, in, out)
		in = out
	}
	wg.Wait()
}

func SelectUsers(in, out chan interface{}) {
	// 	in - string
	// 	out - User
	var wg sync.WaitGroup
	uniq := sync.Map{}
	for emailIface := range in {
		email := emailIface.(string)
		wg.Add(1)
		go func(email string) {
			defer wg.Done()
			user := GetUser(email)
			if _, loaded := uniq.LoadOrStore(user.ID, struct{}{}); !loaded {
				out <- user
			}
		}(email)
	}
	wg.Wait()
}

func SelectMessages(in, out chan interface{}) {
	// 	in - User
	// 	out - MsgID
	usersBatch := make([]User, 0, GetMessagesMaxUsersBatch)
	for userIface := range in {
		usersBatch = append(usersBatch, userIface.(User))
		if len(usersBatch) == GetMessagesMaxUsersBatch {
			SendBatch(usersBatch, out)
			usersBatch = usersBatch[:0]
		}
	}
	if len(usersBatch) > 0 {
		SendBatch(usersBatch, out)
	}
}
func SendBatch(users []User, out chan interface{}) {
	msgIDs, _ := GetMessages(users...)
	for _, id := range msgIDs {
		out <- id
	}
}

func CheckSpam(in, out chan interface{}) {
	// in - MsgID
	// out - MsgData
	sem := make(chan struct{}, HasSpamMaxAsyncRequests)
	var wg sync.WaitGroup
	for idIface := range in {
		sem <- struct{}{}
		id := idIface.(MsgID)
		wg.Add(1)
		go func(id MsgID) {
			defer wg.Done()
			hasSpam, _ := HasSpam(id)
			out <- MsgData{ID: id, HasSpam: hasSpam}
			<-sem
		}(id)
	}
	wg.Wait()
}

func CombineResults(in, out chan interface{}) {
	// in - MsgData
	// out - string
	results := make([]MsgData, 0, 100)
	for msgDataIface := range in {
		results = append(results, msgDataIface.(MsgData))
	}
	sort.Slice(results, func(i, j int) bool {
		if results[i].HasSpam == results[j].HasSpam {
			return results[i].ID < results[j].ID
		}
		return results[i].HasSpam
	})
	for _, r := range results {
		out <- fmt.Sprintf("%v %v", r.HasSpam, r.ID)
	}
}


hhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhh

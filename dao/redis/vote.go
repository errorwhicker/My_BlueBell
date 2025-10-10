package redis

import (
	"errors"
	"fmt"
	"github.com/go-redis/redis"
	"strconv"
	"time"
)

// 投票算法：
// 每一张赞成票给帖子加432分,86400/432=200 -> 每200张赞成票可以给帖子续一天

// 投票的几种可能情况：
// 投1(direction==1)：
// 投过反对票-1   修改差值 = 1-(-1) = 2	-> +2*432
// 没有投过票		修改差值 = 1-0 = 1		-> +432
// 投0(direction==0)：
// 投过反对-1	修改差值 = 1				-> +432
// 投过赞成1		修改差值 = -1			-> -432
// 投-1(direction==-1)：
// 投过赞成1 	修改差值 = -2			-> -432*2
// 没有投过票		修改差值 = -1			-> -432

// 投票限制：
// 发帖一周内允许投票,超过一周不允许投票(减轻redis压力)
// 到期后将帖子赞成数、反对数存储到mysql中
// 到期后删除相应帖子的KeyPostVotedZSetPF字段

const (
	oneWeekInSeconds = 7 * 24 * 60 * 60
	scorePerVote     = 432 //每一票对应的分数
)

var (
	ErrVoteTimeExpire = errors.New("超出投票允许时间")
)

func VoteForPost(userID string, postID string, value float64) error {
	//1.判断是否符合投票限制
	// 从redis中取得发帖时间
	postTime := client.ZScore(getRedisKey(KeyPostTimeZSet), postID).Val()
	if float64(time.Now().Unix())-postTime > oneWeekInSeconds {
		return ErrVoteTimeExpire
	}

	//第2步和第3步放到一个事务中处理
	pipeline := client.TxPipeline()
	//2.修改票数和分数
	//先查找当前用户给该帖子投票的记录
	originValue := client.ZScore(getRedisKey(KeyPostVotedZSetPF+postID), userID).Val()
	diff := value - originValue
	pipeline.ZIncrBy(getRedisKey(KeyPostScoreZSet), diff*scorePerVote, postID)

	//3.修改用户的投票状态：已投票、赞成票or反对票
	if value == 0 {
		//取消投票
		pipeline.ZRem(getRedisKey(KeyPostVotedZSetPF+postID), userID)
	} else {
		//修改状态
		pipeline.ZAdd(getRedisKey(KeyPostVotedZSetPF+postID), redis.Z{
			Score:  value, //赞成票or反对票
			Member: userID,
		})
	}
	_, err := pipeline.Exec()
	return err
}

func CreatePost(postID int64) error {
	pipeline := client.TxPipeline()
	// 帖子时间
	pipeline.ZAdd(getRedisKey(KeyPostTimeZSet), redis.Z{
		Score:  float64(time.Now().Unix()),
		Member: strconv.FormatInt(postID, 10), //这里根据GPT的建议转换成string类型
	})
	//帖子分数
	pipeline.ZAdd(getRedisKey(KeyPostScoreZSet), redis.Z{
		Score:  0,                             //这里qimi老师写的是“float64(time.Now().Unix())”,GPT建议我写0
		Member: strconv.FormatInt(postID, 10), //这里根据GPT的建议转换成string类型
	})
	_, err := pipeline.Exec()
	if err != nil {
		fmt.Println("CreatePost出问题了:", err.Error())
	}

	return err
}

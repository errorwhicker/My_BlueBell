package redis

//redis key相关
//redis key注意使用命名空间的方式命名，方便查询和拆分

const (
	Prefix             = "bluebell:"
	KeyPostTimeZSet    = "post:time"   // zset;帖子及发帖时间
	KeyPostScoreZSet   = "post:score"  // zset;帖子及投票的分数
	KeyPostVotedZSetPF = "post:voted:" // zset;记录用户和投票类型;参数是post id
)

func getRedisKey(key string) string {
	return Prefix + key
}

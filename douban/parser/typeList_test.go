package parser

import (
	"bytes"
	"regexp"
	"testing"
)

func TestTypeReg(t *testing.T) {
	const typeListReg = `<a href="(/typerank\?type_name=[^"]*)"[^>]*>([^<]+)</a>`

	re := regexp.MustCompile(typeListReg)
	content := `
          <span><a href="/typerank?type_name=剧情&type=11&interval_id=100:90&action=">剧情</a></span>
          <span><a href="/typerank?type_name=喜剧&type=24&interval_id=100:90&action=">喜剧</a></span>
          <span><a href="/typerank?type_name=动作&type=5&interval_id=100:90&action=">动作</a></span>
          <span><a href="/typerank?type_name=爱情&type=13&interval_id=100:90&action=">爱情</a></span>
          <span><a href="/typerank?type_name=科幻&type=17&interval_id=100:90&action=">科幻</a></span>
          <span><a href="/typerank?type_name=动画&type=25&interval_id=100:90&action=">动画</a></span>
          <span><a href="/typerank?type_name=悬疑&type=10&interval_id=100:90&action=">悬疑</a></span>
          <span><a href="/typerank?type_name=惊悚&type=19&interval_id=100:90&action=">惊悚</a></span>
          <span><a href="/typerank?type_name=恐怖&type=20&interval_id=100:90&action=">恐怖</a></span>
          <span><a href="/typerank?type_name=纪录片&type=1&interval_id=100:90&action=">纪录片</a></span>
`
	contents := []byte(content)
	contents = bytes.ReplaceAll(contents, []byte("\n"), []byte(""))

	matches := re.FindAllSubmatch(contents, -1)
	println(len(matches))
	for _, m := range matches {
		println(string(m[1]), string(m[2]))
	}
}

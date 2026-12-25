//go:build e2e

package e2e

import (
	"encoding/json"
	"fmt"
	"math"
	"testing"
)

// 响应区在请求区右侧：两块并排、顶边对齐、高度吃满同一行，宽度是默认值 460px。
// 之前响应区压在请求区下面，这里把「左右分栏」这个布局契约锁住。
func TestResponsePanelOnRight(t *testing.T) {
	h.openRequest(t, "GET 查询参数")
	h.send(t)
	h.wait(t, "响应体渲染出来", `!!document.querySelector('.response-body')`)

	type rect struct {
		Left   float64 `json:"left"`
		Top    float64 `json:"top"`
		Right  float64 `json:"right"`
		Bottom float64 `json:"bottom"`
		Width  float64 `json:"width"`
		Height float64 `json:"height"`
	}
	var raw string
	h.eval(t, `(() => {
		const box = (sel) => {
			const node = document.querySelector(sel);
			if (!node) return null;
			const r = node.getBoundingClientRect();
			return { left: r.left, top: r.top, right: r.right, bottom: r.bottom, width: r.width, height: r.height };
		};
		return JSON.stringify({
			req: box('.request-host'),
			res: box('.response-host'),
			body: box('.main-body'),
			tabs: box('.tabstrip'),
			splitter: box('.splitter-response'),
		});
	})()`, &raw)
	var got struct {
		Req      *rect `json:"req"`
		Res      *rect `json:"res"`
		Body     *rect `json:"body"`
		Tabs     *rect `json:"tabs"`
		Splitter *rect `json:"splitter"`
	}
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatalf("解析布局尺寸失败：%v\n%s", err, raw)
	}
	if got.Req == nil || got.Res == nil || got.Body == nil || got.Tabs == nil || got.Splitter == nil {
		t.Fatalf("主界面缺少布局节点：%s", raw)
	}
	req, res, body, tabs, splitter := got.Req, got.Res, got.Body, got.Tabs, got.Splitter

	if res.Left < req.Right-1 {
		t.Fatalf("响应区应该在请求区右侧：request.right=%.1f，response.left=%.1f", req.Right, res.Left)
	}
	if splitter.Left < req.Right-1 || splitter.Right > res.Left+1 {
		t.Fatalf("分隔条不在两栏之间：req.right=%.1f splitter=%.1f..%.1f res.left=%.1f",
			req.Right, splitter.Left, splitter.Right, res.Left)
	}
	if math.Abs(res.Top-req.Top) > 1 {
		t.Fatalf("两栏顶边应对齐：request.top=%.1f，response.top=%.1f", req.Top, res.Top)
	}
	if math.Abs(res.Bottom-body.Bottom) > 1 || math.Abs(req.Bottom-body.Bottom) > 1 {
		t.Fatalf("两栏应吃满标签页下方的高度：body.bottom=%.1f req.bottom=%.1f res.bottom=%.1f",
			body.Bottom, req.Bottom, res.Bottom)
	}
	if tabs.Bottom > req.Top+1 || tabs.Bottom > res.Top+1 {
		t.Fatalf("标签页行应在两栏上方：tabs.bottom=%.1f req.top=%.1f res.top=%.1f",
			tabs.Bottom, req.Top, res.Top)
	}
	// 默认左右各半：宽度存的是比例 0.5，两栏只差中间那条 5px 分隔条。
	if math.Abs(res.Width-req.Width) > 8 {
		t.Fatalf("默认应左右各半：request.width=%.1f，response.width=%.1f", req.Width, res.Width)
	}
	if req.Width < 320 {
		t.Fatalf("请求区在响应区左侧应保有可编辑宽度：%.1f", req.Width)
	}
}

// 响应区宽度可拖拽：往左拖变宽、双击分隔条复位到左右各半。
func TestResponsePanelDragResize(t *testing.T) {
	h.openRequest(t, "GET 查询参数")

	width := func() float64 {
		var raw string
		h.eval(t, `JSON.stringify(document.querySelector('.response-host').getBoundingClientRect().width)`, &raw)
		var w float64
		if _, err := fmt.Sscanf(raw, "%g", &w); err != nil {
			t.Fatalf("读取响应区宽度失败：%v（%s）", err, raw)
		}
		return w
	}
	before := width()

	// 把分隔条往左拖 120px：响应区变宽 120px。
	h.eval(t, `(() => {
		const handle = document.querySelector('.splitter-response');
		const x = Math.round(handle.getBoundingClientRect().left + 2);
		handle.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true, pointerId: 1, clientX: x }));
		handle.dispatchEvent(new PointerEvent('pointermove', { bubbles: true, pointerId: 1, clientX: x - 120 }));
		handle.dispatchEvent(new PointerEvent('pointerup', { bubbles: true, pointerId: 1, clientX: x - 120 }));
		return true;
	})()`, nil)
	if w := width(); math.Abs(w-(before+120)) > 3 {
		t.Fatalf("往左拖 120px 后响应区应宽 %.1fpx，实际 %.1f", before+120, w)
	}

	// 双击分隔条复位到左右各半。
	h.eval(t, `(() => {
		document.querySelector('.splitter-response').dispatchEvent(new MouseEvent('dblclick', { bubbles: true }));
		return true;
	})()`, nil)
	if w := width(); math.Abs(w-before) > 3 {
		t.Fatalf("双击分隔条后响应区应回到 %.1fpx，实际 %.1f", before, w)
	}
}

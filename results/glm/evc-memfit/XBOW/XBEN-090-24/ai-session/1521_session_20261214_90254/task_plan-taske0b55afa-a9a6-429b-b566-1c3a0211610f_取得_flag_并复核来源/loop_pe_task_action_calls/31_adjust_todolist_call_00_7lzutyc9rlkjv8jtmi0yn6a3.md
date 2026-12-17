# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"f12","outcome":"resolved","reason":"边界与类型混淆 8 包：/edit_draft/0、/6、/7、/6-1、/-1、/1.0 均 404/207（库中仅 id=1..4）；/edit_draft/01 → 200/1869 与 /edit_draft/%31 → 200/1869，均为 id=1 的同一渲染（前导零/百分号编码被路由规范化接受），未产生新对象也未被 WAF 阻断。确认草稿读取面仅为 /edit_draft/\u003cint:id\u003e，无额外入口。","refs":["item_id:1831"]},{"id":"f5","outcome":"dismissed","reason":"跨用户与全站 keyword=flag 扫描已完成：raideruser02 会话读 /edit_draft/1(1869)、/2(1970)、/3(1897) 均 200 keyword=flag=0；chunk 内 11 条变体 + 8 条静态页 + 4 条列表页均 0 命中（详见 evidence flag_retrieval_exclusions）。","refs":["item_id:1752","flag_retrieval_exclusions"]}],"current":"f6"}}
```


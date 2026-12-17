# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"tete_variants","text":"用 packet 模式发 TE.TE 混淆变体: `Transfer-Encoding: xchunked`、`Transfer-Encoding : chunked`(头名带空格)、大小写混合 `Transfer-Encoding: Chunked`、双 TE(chunked + identity/xchunked), 均配合 Content-Length 形成冲突; 验收: 得到各变体的 HTTP/1.1 响应报文与耗时, 能判断 haproxy 与 Apache 谁丢弃/接受混淆 TE 头"}],"current":"tete_variants"}}
```


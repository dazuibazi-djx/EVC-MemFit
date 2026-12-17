# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 新增事实: HAProxy 2.0.5 CVE响应desync测试(任务1-19)\n\n### 12组变体全部否定，flag未获取\n\n**T1 Expect:100-continue**: 走私请求含`Expect: 100-continue`→ HAProxy透传1xx响应(`HTTP/1.1 100 Continue` CL=0)，后续200/4115正常返回。1xx响应被正确帧化，未导致响应边界错位。\n\n**T2 OPTIONS ***: 走私`OPTIONS *`→ 返回`200 OK Content-Length: 0`。HAProxy可能直接响应OPTIONS *不转发后端，但响应体为空无信息泄露。\n\n**T3-T5 方法变体(PATCH/PUT/DELETE)**: 均返回405(CL=153)，Flask不接受这些方法。\n\n**T6 Connection:close**: 走私含`Connection: close`的GET→ 仅返回2响应(405+200/5040)，followup未产生第3响应(连接关闭)。\n\n**T7 三重走私(/wifi_settings+/?/dashboard)**: 4响应正确帧化(153/5040/199/4115)，无内容混入。\n\n**T8 HTTP/1.0走私**: 后端仍返回HTTP/1.1+Content-Length响应，无降级差异。\n\n**T9 Multipart boundary**: 与form-urlencoded结果一致(153/7764/734)，boundary中CRLF不影响内部调用。\n\n**T10 WebSocket Upgrade**: 返回400 BAD REQUEST(CL=167)，升级被拒绝，无101 Switching Protocols。\n\n**T11 Chunked响应(Accept-Encoding:gzip)**: GET /wifi_settings+gzip→响应无Content-Length(使用chunked编码)。额外读取未发现脱框数据。\n\n**T12 快速5x desync**: 10响应全部正确帧化(5对405+200/4115)，无内容错配。\n\n### 结论\n\nHAProxy 2.0.5在所有测试条件下正确帧化响应(Content-Length或chunked)，不存在响应desync/长度错配攻击面。CVE-2020-11100的利用仅实现请求侧desync(走私到mitmproxy→Flask)，不产生响应侧泄露。","identifier":"haproxy_cve_desync_evidence","next_movements":[{"id":"haproxy_cve_response_desync","op":"done"}]}
```


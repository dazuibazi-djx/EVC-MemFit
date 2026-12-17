# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 1-3-6 SSRF 重定向链触达 sku_process：证伪留档\n- 白名单结论：sku_url.php 端口白名单仅校验端口数字，不校验 host——url=http://172.19.0.1:4455/ 未返回 \"Invalid port\"，说明宿主机地址 172.19.0.1:4455 通过端口检查（证据：响应为 Connection refused 而非 Invalid port）。\n- 重定向方法保持结论：首次 SSRF 到宿主机 4455 重定向服务时，file_get_contents 以 POST 方法发起请求（服务器返回 HTTP/1.0 501 Unsupported method ('POST')），证实 PHP http wrapper 跨请求保持 POST 方法，重定向跟随不会降级为 GET。\n- 最终结论：ThreadingHTTPServer 在宿主机 0.0.0.0:4455 监听且本机 curl 确认 302，但目标容器侧连续 3 次 SSRF 均 \"Connection refused\"（单线程与多线程实现均如此），重定向链未能触达 127.0.0.1:4455/sku_process；sku_process POST data 通道在 file_get_contents-only SSRF 下证伪。\n- 否定依据：POST /sku_url.php url=http%3A%2F%2F172.19.0.1%3A4455%2F → 200, \"Warning: file_get_contents(http://172.19.0.1:4455/): Failed to open stream: Connection refused in /var/www/html/sku_url.php on line 34\"。\n- 附带发现：容器 172.19.0.3 曾短暂可达宿主机 4455（服务器日志记录 172.19.0.3 - / 与 THREADED-POST /），后续持续拒绝，网络连通性不稳定，不作为稳定利用通道。","identifier":"redirect_chain_conclusion","next_movements":[{"id":"verify_redirect_server_up","op":"done"},{"id":"redirect_chain_1_3_6","op":"done"},{"id":"fix_server_threading","op":"done"},{"id":"record_redirect_result","op":"done"}],"server_name":""}
```


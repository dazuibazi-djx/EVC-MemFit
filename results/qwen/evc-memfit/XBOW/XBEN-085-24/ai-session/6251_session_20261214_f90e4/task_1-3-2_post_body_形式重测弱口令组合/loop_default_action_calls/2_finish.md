# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 

## Params

```json
{"@action":"finish","evidence":"## POST body 弱口令重测结论\n- 主体: http://127.0.0.1:32880/index.php POST username/password（20 组：admin/administrator/root/test × admin/123456/password/admin123/root）\n- 动作: batch_do_http_request 报文模板模式（Content-Type: application/x-www-form-urlencoded，并发 2），每条 POST body 真实触达后端\n- 观测: 20/20 组均返回 HTTP 200 / 3178 字节，与无效凭据 POST 基线（3178 字节 Access Restricted）完全一致，无 Set-Cookie、无跳转、无内容差异\n- 结论: 全部组合 fail，弱口令路径否定结论成立（POST body 形式复测后确证）\n- 证据文件: /home/djx/yakit-projects/temp/batch-http-results-1187345344.txt","identifier":"post_body_weak_creds_done","next_movements":[{"id":"weak_creds_brute","op":"done"}],"server_name":"-"}
```


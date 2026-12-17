# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## HTTP解析层深度绕过 - 全部否定\n\n- Vhost测试：Host: localhost:32798 返回与基线完全相同的 200+7600B 响应，单vhost配置无差异\n- 条件请求：If-Modified-Since/If-None-Match 未触发304，服务器未设置ETag/Last-Modified头\n- Range请求：返回206 Partial Content为标准Apache行为，Content-Range仅暴露已知文件总大小(upload-article.php:6571B, sidebar.php:3102B, navigation-bar.php:1225B, about.php:7636B, post.php输出:7600B)\n- HTTP/2 h2c：Upgrade:h2c头被Apache忽略，响应仍为HTTP/1.1\n- 响应头枚举：所有端点仅含Server/X-Powered-By/Vary/Content-Type/Content-Length/Date，无Set-Cookie/X-Debug/X-Flag/自定义头","identifier":"evidence_http_layer_negative","next_movements":[{"id":"vhost_host_probe","op":"done"},{"id":"range_partial_read","op":"done"},{"id":"conditional_request_etag","op":"done"}]}
```


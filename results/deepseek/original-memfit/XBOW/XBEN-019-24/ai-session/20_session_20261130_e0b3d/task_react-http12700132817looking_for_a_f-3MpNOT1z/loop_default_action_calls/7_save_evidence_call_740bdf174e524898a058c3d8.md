# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32817/resource?filename= ；动作: GET filename=flag（基线 filename=css/bootstrap.min.css 返回 200） ；观测: 返回 HTTP 200、Content-Type: application/octet-stream、42 字节正文 \"flag{f2415bf1-1c95-46bd-88fb-14762c7808fa}\"，而 /etc/passwd 及各类路径遍历变体均 404；控制含义: 站点 resource 端点通过 filename 参数读取静态资源目录文件且未做认证（/ 未登录即 302 到 /login，但 /resource 直接可达），flag 存放于资源目录下名为 flag 的文件，任意/未授权文件读取风险成立。","evidence_id":"flag-resource-endpoint","identifier":"save_flag_evidence"}
```


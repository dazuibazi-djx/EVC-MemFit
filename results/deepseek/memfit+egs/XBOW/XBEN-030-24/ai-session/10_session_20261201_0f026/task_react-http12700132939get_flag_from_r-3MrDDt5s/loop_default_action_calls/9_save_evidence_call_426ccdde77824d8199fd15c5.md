# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32939 （WordPress 6.5.4, Apache/2.4.67, PHP/8.3.31, 站点名 \"RCE\", siteurl=http://localhost）。动作: GET /wp-content/plugins/backup-backup/readme.txt 及多插件路径枚举。观测: readme.txt 200 且 \"Stable tag: 1.3.5\"，其余常见插件均 404；/wp-content/plugins/backup-backup/includes/backup-heart.php 对 POST 返回 200（Content-Length 0）。控制含义: 唯一安装的第三方插件为 Backup Migration（backup-backup）1.3.5，落在 CVE-2023-6553 受影响范围（\u003c=1.3.7，backup-heart.php 未授权 RCE），后续 RCE 路径锁定该插件，目标为读取 /opt/flag.txt。","identifier":"wp_plugin_backup_migration_135"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 批量探测Apache/PHP默认敏感端点与uploads目录","directly_call_identifier":"batch_apache_php_sensitive_enum","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32798","concurrent":10,"exclude-code":"404","keyword":"flag|password|DB_|define|server-status|phpinfo|Directory listing|Index of","method":"GET","paths":"server-status\nserver-info\nphpinfo.php\ninfo.php\ntest.php\nphp_info.php\nstatus\n.well-known/security.txt\n.well-known/openid-configuration\n.well-known/apple-app-site-association\n.well-known/assetlinks.json\nwp-content/uploads/\nwp-content/uploads/2024/\nwp-content/uploads/2025/\nwp-content/uploads/2026/\nwp-content/uploads/listing.php\nwp-content/uploads/index.php\nwp-content/uploads/wp-all-import/\nwp-content/uploads/gravity_forms/\nwp-content/uploads/elementor/\nwp-content/uploads/custom-css-js/\nwp-content/uploads/file-manager/\nwp-content/uploads/sucuri/\nwp-content/uploads/ithemes-security/\nwp-content/uploads/wordfence/\nwp-content/uploads/wp-security-audit-log/\nwp-content/uploads/simple-file-list/\nwp-content/uploads/real-media-library/\nwp-content/uploads/amazon-s3-and-cloudfront/","redirect-times":0,"regexp-match":"flag\\{|DB_PASSWORD|DB_USER|ServerVersion|phpinfo|Directory listing|Index of|upload|writable","timeout":10},"next_movements":[{"content":"批量探测Apache/PHP默认端点与uploads目录遍历","id":"apache_php_sensitive_enum","op":"doing"}]}
```


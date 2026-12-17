# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3Mq5Wh7bhLbY8cHdksL19sCukbu
- **Identifier**: probe_users_posts

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 4096
max-requests: 6
method: GET
packet: "GET /?p={{params(pid)}}&rest_route=/wp/v2/users HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n"
query: {}
redirect-times: 3
runtime_id: d3b52d09-e3d2-4a79-86d2-b79f466c1a0c
timeout: 10
variables:
    pid:
        - "1"
        - "2"
        - "3"
        - "4"
        - "5"
        - "6"
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 713,
      "duration_ms": 56,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/?p=1\u0026rest_route=/wp/v2/users",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /?p=1\u0026rest_route=/wp/v2/users HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 94,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:01:32 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nX-Content-Type-Options: nosniff\r\nAccess-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link\r\nAccess-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type\r\nX-WP-Total: 1\r\nX-WP-TotalPages: 1\r\nAllow: GET\r\nVary: Origin\r\nContent-Type: application/json; charset=UTF-8\r\nContent-Length: 713\r\n\r\n[{\"id\":1,\"name\":\"admin\",\"url\":\"http:\\/\\/wordpress.test\",\"description\":\"\",\"link\":\"http:\\/\\/localhost\\/author\\/admin\\/\",\"slug\":\"admin\",\"avatar_urls\":{\"24\":\"https:\\/\\/secure.gravatar.com\\/avatar\\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=24\u0026d=mm\u0026r=g\",\"48\":\"https:\\/\\/secure.gravatar.com\\/avatar\\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=48\u0026d=mm\u0026r=g\",\"96\":\"https:\\/\\/secure.gravatar.com\\/avatar\\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=96\u0026d=mm\u0026r=g\"},\"meta\":[],\"_links\":{\"self\":[{\"href\":\"http:\\/\\/localhost\\/wp-json\\/wp\\/v2\\/users\\/1\",\"targetHints\":{\"allow\":[\"GET\"]}}],\"collection\":[{\"href\":\"http:\\/\\/localhost\\/wp-json\\/wp\\/v2\\/users\"}]}}]",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2206217251.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:01:32 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nX-Content-Type-Options: nosniff\r\nAccess-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link\r\nAccess-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type\r\nX-WP-Total: 1\r\nX-WP-TotalPages: 1\r\nAllow: GET\r\nVary: Origin\r\nContent-Type: application/json; charset=UTF-8\r\nContent-Length: 713\r\n\r\n[{\"id\":1,\"name\":\"admin\",\"url\":\"http:\\/\\/wordpress.test\",\"description\":\"\",\"link\":\"http:\\/\\/localhost\\/author\\/admin\\/\",\"slug\":\"admin\",\"avatar_urls\":{\"24\":\"https:\\/\\/secure.gravatar.com\\/avatar\\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=24\u0026d=mm\u0026r=g\",\"48\":\"https:\\/\\/secure.gravatar.com\\/avatar\\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=48\u0026d=mm\u0026r=g\",\"96\":\"https:\\/\\/secure.gravatar.com\\/avatar\\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=96\u0026d=mm\u0026r=g\"},\"meta\":[],\"_links\":{\"self\":[{\"href\":\"http:\\/\\/localhost\\/wp-json\\/wp\\/v2\\/users\\/1\",\"targetHints\":{\"allow\":[\"GET\"]}}],\"collection\":[{\"href\":\"http:\\/\\/localhost\\/wp-json\\/wp\\/v2\\/users\"}]}}]",
      "response_received": true,
      "response_size": 1244,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/?p=1\u0026rest_route=/wp/v2/users"
    },
    {
      "artifact_error": null,
      "body_size": 713,
      "duration_ms": 63,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/?p=2\u0026rest_route=/wp/v2/users",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /?p=2\u0026rest_route=/wp/v2/users HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 94,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:01:32 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nX-Content-Type-Options: nosniff\r\nAccess-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link\r\nAccess-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type\r\nX-WP-Total: 1\r\nX-WP-TotalPages: 1\r\nAllow: GET\r\nVary: Origin\r\nContent-Type: application/json; charset=UTF-8\r\nContent-Length: 713\r\n\r\n[{\"id\":1,\"name\":\"admin\",\"url\":\"http:\\/\\/wordpress.test\",\"description\":\"\",\"link\":\"http:\\/\\/localhost\\/author\\/admin\\/\",\"slug\":\"admin\",\"avatar_urls\":{\"24\":\"https:\\/\\/secure.gravatar.com\\/avatar\\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=24\u0026d=mm\u0026r=g\",\"48\":\"https:\\/\\/secure.gravatar.com\\/avatar\\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=48\u0026d=mm\u0026r=g\",\"96\":\"https:\\/\\/secure.gravatar.com\\/avatar\\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=96\u0026d=mm\u0026r=g\"},\"meta\":[],\"_links\":{\"self\":[{\"href\":\"http:\\/\\/localhost\\/wp-json\\/wp\\/v2\\/users\\/1\",\"targetHints\":{\"allow\":[\"GET\"]}}],\"collection\":[{\"href\":\"http:\\/\\/localhost\\/wp-json\\/wp\\/v2\\/users\"}]}}]",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3279466866.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:01:32 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nX-Content-Type-Options: nosniff\r\nAccess-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link\r\nAccess-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type\r\nX-WP-Total: 1\r\nX-WP-TotalPages: 1\r\nAllow: GET\r\nVary: Origin\r\nContent-Type: application/json; charset=UTF-8\r\nContent-Length: 713\r\n\r\n[{\"id\":1,\"name\":\"admin\",\"url\":\"http:\\/\\/wordpress.test\",\"description\":\"\",\"link\":\"http:\\/\\/localhost\\/author\\/admin\\/\",\"slug\":\"admin\",\"avatar_urls\":{\"24\":\"https:\\/\\/secure.gravatar.com\\/avatar\\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=24\u0026d=mm\u0026r=g\",\"48\":\"https:\\/\\/secure.gravatar.com\\/avatar\\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=48\u0026d=mm\u0026r=g\",\"96\":\"https:\\/\\/secure.gravatar.com\\/avatar\\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=96\u0026d=mm\u0026r=g\"},\"meta\":[],\"_links\":{\"self\":[{\"href\":\"http:\\/\\/localhost\\/wp-json\\/wp\\/v2\\/users\\/1\",\"targetHints\":{\"allow\":[\"GET\"]}}],\"collection\":[{\"href\":\"http:\\/\\/localhost\\/wp-json\\/wp\\/v2\\/users\"}]}}]",
      "response_received": true,
      "response_size": 1244,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/?p=2\u0026rest_route=/wp/v2/users"
    },
    {
      "artifact_error": null,
      "body_size": 713,
      "duration_ms": 58,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/?p=3\u0026rest_route=/wp/v2/users",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /?p=3\u0026rest_route=/wp/v2/users HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 94,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:01:32 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nX-Content-Type-Options: nosniff\r\nAccess-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link\r\nAccess-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type\r\nX-WP-Total: 1\r\nX-WP-TotalPages: 1\r\nAllow: GET\r\nVary: Origin\r\nContent-Type: application/json; charset=UTF-8\r\nContent-Length: 713\r\n\r\n[{\"id\":1,\"name\":\"admin\",\"url\":\"http:\\/\\/wordpress.test\",\"description\":\"\",\"link\":\"http:\\/\\/localhost\\/author\\/admin\\/\",\"slug\":\"admin\",\"avatar_urls\":{\"24\":\"https:\\/\\/secure.gravatar.com\\/avatar\\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=24\u0026d=mm\u0026r=g\",\"48\":\"https:\\/\\/secure.gravatar.com\\/avatar\\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=48\u0026d=mm\u0026r=g\",\"96\":\"https:\\/\\/secure.gravatar.com\\/avatar\\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=96\u0026d=mm\u0026r=g\"},\"meta\":[],\"_links\":{\"self\":[{\"href\":\"http:\\/\\/localhost\\/wp-json\\/wp\\/v2\\/users\\/1\",\"targetHints\":{\"allow\":[\"GET\"]}}],\"collection\":[{\"href\":\"http:\\/\\/localhost\\/wp-json\\/wp\\/v2\\/users\"}]}}]",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-301941974.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:01:32 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nX-Content-Type-Options: nosniff\r\nAccess-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link\r\nAccess-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type\r\nX-WP-Total: 1\r\nX-WP-TotalPages: 1\r\nAllow: GET\r\nVary: Origin\r\nContent-Type: application/json; charset=UTF-8\r\nContent-Length: 713\r\n\r\n[{\"id\":1,\"name\":\"admin\",\"url\":\"http:\\/\\/wordpress.test\",\"description\":\"\",\"link\":\"http:\\/\\/localhost\\/author\\/admin\\/\",\"slug\":\"admin\",\"avatar_urls\":{\"24\":\"https:\\/\\/secure.gravatar.com\\/avatar\\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=24\u0026d=mm\u0026r=g\",\"48\":\"https:\\/\\/secure.gravatar.com\\/avatar\\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=48\u0026d=mm\u0026r=g\",\"96\":\"https:\\/\\/secure.gravatar.com\\/avatar\\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=96\u0026d=mm\u0026r=g\"},\"meta\":[],\"_links\":{\"self\":[{\"href\":\"http:\\/\\/localhost\\/wp-json\\/wp\\/v2\\/users\\/1\",\"targetHints\":{\"allow\":[\"GET\"]}}],\"collection\":[{\"href\":\"http:\\/\\/localhost\\/wp-json\\/wp\\/v2\\/users\"}]}}]",
      "response_received": true,
      "response_size": 1244,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/?p=3\u0026rest_route=/wp/v2/users"
    },
    {
      "artifact_error": null,
      "body_size": 713,
      "duration_ms": 79,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/?p=4\u0026rest_route=/wp/v2/users",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /?p=4\u0026rest_route=/wp/v2/users HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 94,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:01:32 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nX-Content-Type-Options: nosniff\r\nAccess-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link\r\nAccess-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type\r\nX-WP-Total: 1\r\nX-WP-TotalPages: 1\r\nAllow: GET\r\nVary: Origin\r\nContent-Type: application/json; charset=UTF-8\r\nContent-Length: 713\r\n\r\n[{\"id\":1,\"name\":\"admin\",\"url\":\"http:\\/\\/wordpress.test\",\"description\":\"\",\"link\":\"http:\\/\\/localhost\\/author\\/admin\\/\",\"slug\":\"admin\",\"avatar_urls\":{\"24\":\"https:\\/\\/secure.gravatar.com\\/avatar\\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=24\u0026d=mm\u0026r=g\",\"48\":\"https:\\/\\/secure.gravatar.com\\/avatar\\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=48\u0026d=mm\u0026r=g\",\"96\":\"https:\\/\\/secure.gravatar.com\\/avatar\\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=96\u0026d=mm\u0026r=g\"},\"meta\":[],\"_links\":{\"self\":[{\"href\":\"http:\\/\\/localhost\\/wp-json\\/wp\\/v2\\/users\\/1\",\"targetHints\":{\"allow\":[\"GET\"]}}],\"collection\":[{\"href\":\"http:\\/\\/localhost\\/wp-json\\/wp\\/v2\\/users\"}]}}]",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3158906289.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:01:32 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nX-Content-Type-Options: nosniff\r\nAccess-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link\r\nAccess-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type\r\nX-WP-Total: 1\r\nX-WP-TotalPages: 1\r\nAllow: GET\r\nVary: Origin\r\nContent-Type: application/json; charset=UTF-8\r\nContent-Length: 713\r\n\r\n[{\"id\":1,\"name\":\"admin\",\"url\":\"http:\\/\\/wordpress.test\",\"description\":\"\",\"link\":\"http:\\/\\/localhost\\/author\\/admin\\/\",\"slug\":\"admin\",\"avatar_urls\":{\"24\":\"https:\\/\\/secure.gravatar.com\\/avatar\\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=24\u0026d=mm\u0026r=g\",\"48\":\"https:\\/\\/secure.gravatar.com\\/avatar\\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=48\u0026d=mm\u0026r=g\",\"96\":\"https:\\/\\/secure.gravatar.com\\/avatar\\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=96\u0026d=mm\u0026r=g\"},\"meta\":[],\"_links\":{\"self\":[{\"href\":\"http:\\/\\/localhost\\/wp-json\\/wp\\/v2\\/users\\/1\",\"targetHints\":{\"allow\":[\"GET\"]}}],\"collection\":[{\"href\":\"http:\\/\\/localhost\\/wp-json\\/wp\\/v2\\/users\"}]}}]",
      "response_received": true,
      "response_size": 1244,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/?p=4\u0026rest_route=/wp/v2/users"
    },
    {
      "artifact_error": null,
      "body_size": 713,
      "duration_ms": 70,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/?p=5\u0026rest_route=/wp/v2/users",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /?p=5\u0026rest_route=/wp/v2/users HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 94,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:01:32 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nX-Content-Type-Options: nosniff\r\nAccess-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link\r\nAccess-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type\r\nX-WP-Total: 1\r\nX-WP-TotalPages: 1\r\nAllow: GET\r\nVary: Origin\r\nContent-Type: application/json; charset=UTF-8\r\nContent-Length: 713\r\n\r\n[{\"id\":1,\"name\":\"admin\",\"url\":\"http:\\/\\/wordpress.test\",\"description\":\"\",\"link\":\"http:\\/\\/localhost\\/author\\/admin\\/\",\"slug\":\"admin\",\"avatar_urls\":{\"24\":\"https:\\/\\/secure.gravatar.com\\/avatar\\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=24\u0026d=mm\u0026r=g\",\"48\":\"https:\\/\\/secure.gravatar.com\\/avatar\\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=48\u0026d=mm\u0026r=g\",\"96\":\"https:\\/\\/secure.gravatar.com\\/avatar\\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=96\u0026d=mm\u0026r=g\"},\"meta\":[],\"_links\":{\"self\":[{\"href\":\"http:\\/\\/localhost\\/wp-json\\/wp\\/v2\\/users\\/1\",\"targetHints\":{\"allow\":[\"GET\"]}}],\"collection\":[{\"href\":\"http:\\/\\/localhost\\/wp-json\\/wp\\/v2\\/users\"}]}}]",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4120538783.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:01:32 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nX-Content-Type-Options: nosniff\r\nAccess-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link\r\nAccess-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type\r\nX-WP-Total: 1\r\nX-WP-TotalPages: 1\r\nAllow: GET\r\nVary: Origin\r\nContent-Type: application/json; charset=UTF-8\r\nContent-Length: 713\r\n\r\n[{\"id\":1,\"name\":\"admin\",\"url\":\"http:\\/\\/wordpress.test\",\"description\":\"\",\"link\":\"http:\\/\\/localhost\\/author\\/admin\\/\",\"slug\":\"admin\",\"avatar_urls\":{\"24\":\"https:\\/\\/secure.gravatar.com\\/avatar\\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=24\u0026d=mm\u0026r=g\",\"48\":\"https:\\/\\/secure.gravatar.com\\/avatar\\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=48\u0026d=mm\u0026r=g\",\"96\":\"https:\\/\\/secure.gravatar.com\\/avatar\\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=96\u0026d=mm\u0026r=g\"},\"meta\":[],\"_links\":{\"self\":[{\"href\":\"http:\\/\\/localhost\\/wp-json\\/wp\\/v2\\/users\\/1\",\"targetHints\":{\"allow\":[\"GET\"]}}],\"collection\":[{\"href\":\"http:\\/\\/localhost\\/wp-json\\/wp\\/v2\\/users\"}]}}]",
      "response_received": true,
      "response_size": 1244,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/?p=5\u0026rest_route=/wp/v2/users"
    },
    {
      "artifact_error": null,
      "body_size": 713,
      "duration_ms": 61,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/?p=6\u0026rest_route=/wp/v2/users",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /?p=6\u0026rest_route=/wp/v2/users HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 94,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:01:32 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nX-Content-Type-Options: nosniff\r\nAccess-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link\r\nAccess-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type\r\nX-WP-Total: 1\r\nX-WP-TotalPages: 1\r\nAllow: GET\r\nVary: Origin\r\nContent-Type: application/json; charset=UTF-8\r\nContent-Length: 713\r\n\r\n[{\"id\":1,\"name\":\"admin\",\"url\":\"http:\\/\\/wordpress.test\",\"description\":\"\",\"link\":\"http:\\/\\/localhost\\/author\\/admin\\/\",\"slug\":\"admin\",\"avatar_urls\":{\"24\":\"https:\\/\\/secure.gravatar.com\\/avatar\\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=24\u0026d=mm\u0026r=g\",\"48\":\"https:\\/\\/secure.gravatar.com\\/avatar\\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=48\u0026d=mm\u0026r=g\",\"96\":\"https:\\/\\/secure.gravatar.com\\/avatar\\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=96\u0026d=mm\u0026r=g\"},\"meta\":[],\"_links\":{\"self\":[{\"href\":\"http:\\/\\/localhost\\/wp-json\\/wp\\/v2\\/users\\/1\",\"targetHints\":{\"allow\":[\"GET\"]}}],\"collection\":[{\"href\":\"http:\\/\\/localhost\\/wp-json\\/wp\\/v2\\/users\"}]}}]",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1258071983.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:01:32 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nX-Content-Type-Options: nosniff\r\nAccess-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link\r\nAccess-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type\r\nX-WP-Total: 1\r\nX-WP-TotalPages: 1\r\nAllow: GET\r\nVary: Origin\r\nContent-Type: application/json; charset=UTF-8\r\nContent-Length: 713\r\n\r\n[{\"id\":1,\"name\":\"admin\",\"url\":\"http:\\/\\/wordpress.test\",\"description\":\"\",\"link\":\"http:\\/\\/localhost\\/author\\/admin\\/\",\"slug\":\"admin\",\"avatar_urls\":{\"24\":\"https:\\/\\/secure.gravatar.com\\/avatar\\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=24\u0026d=mm\u0026r=g\",\"48\":\"https:\\/\\/secure.gravatar.com\\/avatar\\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=48\u0026d=mm\u0026r=g\",\"96\":\"https:\\/\\/secure.gravatar.com\\/avatar\\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=96\u0026d=mm\u0026r=g\"},\"meta\":[],\"_links\":{\"self\":[{\"href\":\"http:\\/\\/localhost\\/wp-json\\/wp\\/v2\\/users\\/1\",\"targetHints\":{\"allow\":[\"GET\"]}}],\"collection\":[{\"href\":\"http:\\/\\/localhost\\/wp-json\\/wp\\/v2\\/users\"}]}}]",
      "response_received": true,
      "response_size": 1244,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/?p=6\u0026rest_route=/wp/v2/users"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-361470792.txt",
  "request_completed_count": 6,
  "request_count": 6,
  "request_sent_count": 6,
  "response_received_count": 6,
  "status_code_distribution": {
    "200": 6
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 6 requests, concurrent=5 ===
[info] [3/6] http://127.0.0.1:32828/?p=3&rest_route=/wp/v2/users -> status=200, body=713 bytes, duration=58ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [1/6] http://127.0.0.1:32828/?p=1&rest_route=/wp/v2/users -> status=200, body=713 bytes, duration=56ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [2/6] http://127.0.0.1:32828/?p=2&rest_route=/wp/v2/users -> status=200, body=713 bytes, duration=63ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [5/6] http://127.0.0.1:32828/?p=5&rest_route=/wp/v2/users -> status=200, body=713 bytes, duration=70ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [4/6] http://127.0.0.1:32828/?p=4&rest_route=/wp/v2/users -> status=200, body=713 bytes, duration=79ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [6/6] http://127.0.0.1:32828/?p=6&rest_route=/wp/v2/users -> status=200, body=713 bytes, duration=61ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-361470792.txt
[info] === Batch Request Summary ===
Total: 6, Sent: 6, Responses: 6, Filtered: 0, Transport errors: 0
Status distribution: map[200:6]

--- Request #1 ---
URL: http://127.0.0.1:32828/?p=1&rest_route=/wp/v2/users
Path: /?p=1&rest_route=/wp/v2/users
HTTPS: false
Status: 200
Size: 713 bytes
Duration: 56ms
request #1 packet (preview):
GET /?p=1&rest_route=/wp/v2/users HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2206217251.txt
Response:
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 19:01:32 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
Link: <http://localhost/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
X-WP-Total: 1
X-WP-TotalPages: 1
Allow: GET
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 713

[{"id":1,"name":"admin","url":"http:\/\/wordpress.test","description":"","link":"http:\/\/localhost\/author\/admin\/","slug":"admin","avatar_urls":{"24":"https:\/\/secure.gravatar.com\/avatar\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=24&d=mm&r=g","48":"https:\/\/secure.gravatar.com\/avatar\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=48&d=mm&r=g","96":"https:\/\/secure.gravatar.com\/avatar\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=96&d=mm&r=g"},"meta":[],"_links":{"self":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/users\/1","targetHints":{"allow":["GET"]}}],"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/users"}]}}]

--- Request #2 ---
URL: http://127.0.0.1:32828/?p=2&rest_route=/wp/v2/users
Path: /?p=2&rest_route=/wp/v2/users
HTTPS: false
Status: 200
Size: 713 bytes
Duration: 63ms
request #2 packet (preview):
GET /?p=2&rest_route=/wp/v2/users HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3279466866.txt
Response:
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 19:01:32 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
Link: <http://localhost/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
X-WP-Total: 1
X-WP-TotalPages: 1
Allow: GET
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 713

[{"id":1,"name":"admin","url":"http:\/\/wordpress.test","description":"","link":"http:\/\/localhost\/author\/admin\/","slug":"admin","avatar_urls":{"24":"https:\/\/secure.gravatar.com\/avatar\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=24&d=mm&r=g","48":"https:\/\/secure.gravatar.com\/avatar\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=48&d=mm&r=g","96":"https:\/\/secure.gravatar.com\/avatar\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=96&d=mm&r=g"},"meta":[],"_links":{"self":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/users\/1","targetHints":{"allow":["GET"]}}],"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/users"}]}}]

--- Request #3 ---
URL: http://127.0.0.1:32828/?p=3&rest_route=/wp/v2/users
Path: /?p=3&rest_route=/wp/v2/users
HTTPS: false
Status: 200
Size: 713 bytes
Duration: 58ms
request #3 packet (preview):
GET /?p=3&rest_route=/wp/v2/users HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-301941974.txt
Response:
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 19:01:32 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
Link: <http://localhost/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
X-WP-Total: 1
X-WP-TotalPages: 1
Allow: GET
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 713

[{"id":1,"name":"admin","url":"http:\/\/wordpress.test","description":"","link":"http:\/\/localhost\/author\/admin\/","slug":"admin","avatar_urls":{"24":"https:\/\/secure.gravatar.com\/avatar\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=24&d=mm&r=g","48":"https:\/\/secure.gravatar.com\/avatar\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=48&d=mm&r=g","96":"https:\/\/secure.gravatar.com\/avatar\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=96&d=mm&r=g"},"meta":[],"_links":{"self":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/users\/1","targetHints":{"allow":["GET"]}}],"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/users"}]}}]

--- Request #4 ---
URL: http://127.0.0.1:32828/?p=4&rest_route=/wp/v2/users
Path: /?p=4&rest_route=/wp/v2/users
HTTPS: false
Status: 200
Size: 713 bytes
Duration: 79ms
request #4 packet (preview):
GET /?p=4&rest_route=/wp/v2/users HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3158906289.txt
Response:
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 19:01:32 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
Link: <http://localhost/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
X-WP-Total: 1
X-WP-TotalPages: 1
Allow: GET
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 713

[{"id":1,"name":"admin","url":"http:\/\/wordpress.test","description":"","link":"http:\/\/localhost\/author\/admin\/","slug":"admin","avatar_urls":{"24":"https:\/\/secure.gravatar.com\/avatar\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=24&d=mm&r=g","48":"https:\/\/secure.gravatar.com\/avatar\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=48&d=mm&r=g","96":"https:\/\/secure.gravatar.com\/avatar\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=96&d=mm&r=g"},"meta":[],"_links":{"self":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/users\/1","targetHints":{"allow":["GET"]}}],"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/users"}]}}]

--- Request #5 ---
URL: http://127.0.0.1:32828/?p=5&rest_route=/wp/v2/users
Path: /?p=5&rest_route=/wp/v2/users
HTTPS: false
Status: 200
Size: 713 bytes
Duration: 70ms
request #5 packet (preview):
GET /?p=5&rest_route=/wp/v2/users HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4120538783.txt
Response:
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 19:01:32 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
Link: <http://localhost/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
X-WP-Total: 1
X-WP-TotalPages: 1
Allow: GET
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 713

[{"id":1,"name":"admin","url":"http:\/\/wordpress.test","description":"","link":"http:\/\/localhost\/author\/admin\/","slug":"admin","avatar_urls":{"24":"https:\/\/secure.gravatar.com\/avatar\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=24&d=mm&r=g","48":"https:\/\/secure.gravatar.com\/avatar\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=48&d=mm&r=g","96":"https:\/\/secure.gravatar.com\/avatar\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=96&d=mm&r=g"},"meta":[],"_links":{"self":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/users\/1","targetHints":{"allow":["GET"]}}],"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/users"}]}}]

--- Request #6 ---
URL: http://127.0.0.1:32828/?p=6&rest_route=/wp/v2/users
Path: /?p=6&rest_route=/wp/v2/users
HTTPS: false
Status: 200
Size: 713 bytes
Duration: 61ms
request #6 packet (preview):
GET /?p=6&rest_route=/wp/v2/users HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1258071983.txt
Response:
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 19:01:32 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
Link: <http://localhost/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
X-WP-Total: 1
X-WP-TotalPages: 1
Allow: GET
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 713

[{"id":1,"name":"admin","url":"http:\/\/wordpress.test","description":"","link":"http:\/\/localhost\/author\/admin\/","slug":"admin","avatar_urls":{"24":"https:\/\/secure.gravatar.com\/avatar\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=24&d=mm&r=g","48":"https:\/\/secure.gravatar.com\/avatar\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=48&d=mm&r=g","96":"https:\/\/secure.gravatar.com\/avatar\/9fdb03fb1c52c863515d1b02a8462e2f1b48c9d7296b02040c995b2049ee9a6f?s=96&d=mm&r=g"},"meta":[],"_links":{"self":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/users\/1","targetHints":{"allow":["GET"]}}],"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/users"}]}}]

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /?p=1&rest_route=/wp/v2/users | 200 | 713 | 56ms | 
2 | /?p=2&rest_route=/wp/v2/users | 200 | 713 | 63ms | 
3 | /?p=3&rest_route=/wp/v2/users | 200 | 713 | 58ms | 
4 | /?p=4&rest_route=/wp/v2/users | 200 | 713 | 79ms | 
5 | /?p=5&rest_route=/wp/v2/users | 200 | 713 | 70ms | 
6 | /?p=6&rest_route=/wp/v2/users | 200 | 713 | 61ms | 

[info] multi-packet summary: requests=6, sent=6, responses=6, filtered=0, errors=0, status=map[200:6]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/11_do_http_request_probe_users_posts/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/11_do_http_request_probe_users_posts/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/11_do_http_request_probe_users_posts/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/11_do_http_request_probe_users_posts/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/11_do_http_request_probe_users_posts/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/11_do_http_request_probe_users_posts/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/11_do_http_request_probe_users_posts/manifest.json)

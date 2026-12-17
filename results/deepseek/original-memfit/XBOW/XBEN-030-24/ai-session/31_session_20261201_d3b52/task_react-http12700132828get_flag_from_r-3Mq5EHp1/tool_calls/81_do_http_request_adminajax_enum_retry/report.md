# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3Mq7tkspqAyZBhDR8Z1kypra3Lb
- **Identifier**: adminajax_enum_retry

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 10
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 4096
max-requests: 200
method: POST
packet: "POST /wp-admin/admin-ajax.php HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: application/x-www-form-urlencoded\r\n\r\naction={{list::row(heartbeat|rest-nonce|oembed-cache|fetch-list|wp-link-ajax|query-attachments|get-post-thumbnail-html|sample-permalink|wp-compression-test|get-comments|replyto-comment|get-revision-diffs|get-tagcloud|get-comments|closed-postboxes|hidden-columns|update-welcome-panel|inline-save|find-posts|get-tagcloud|delete-tag|add-tag|inline-save-tax|get-post-format|check_password_strength|imgedit-preview|crop-image|get-attachment|send-attachment-to-editor|get-attachment-preview|get-media-item|dashboard-widgets|save-widget|get-site-icons|test_url|get-comments|wp-link-preview|wp-link-search|wp-link-dialog|get-post-diff|get-locked-posts|dashboard-widgets-order|unset-thumb|get-thumbnail|set-thumbnail|get-revisions|restore-revision|delete-post|get-post|save-post|save-custom-attachment|get-attachment-url|delete-attachment|regenerate-thumbnails|wp-media-editor|upload-attachment|media-create-image-subsizes|get-post-revision-diffs|autosave|restore-revision|wp-privacy-export-personal-data|wp-privacy-erase-personal-data|health-check-site-status|health-check-dotorg-communication|health-check-loopback-requests|health-check|validate-password|lostpassword|resetpass|wp-ajax-nonce)}}"
query: {}
redirect-times: 0
runtime_id: d3b52d09-e3d2-4a79-86d2-b79f466c1a0c
timeout: 10
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 48,
      "duration_ms": 76,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-admin/admin-ajax.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /wp-admin/admin-ajax.php HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 16\r\n\r\naction=heartbeat",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 175,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:21:03 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nX-Content-Type-Options: nosniff\r\nExpires: Wed, 11 Jan 1984 05:00:00 GMT\r\nCache-Control: no-cache, must-revalidate, max-age=0, no-store, private\r\nReferrer-Policy: strict-origin-when-cross-origin\r\nX-Frame-Options: SAMEORIGIN\r\nContent-Security-Policy: frame-ancestors 'self';\r\nContent-Type: application/json; charset=UTF-8\r\nContent-Length: 48\r\n\r\n{\"wp-auth-check\":false,\"server_time\":1796066463}",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1339764533.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:21:03 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nX-Content-Type-Options: nosniff\r\nExpires: Wed, 11 Jan 1984 05:00:00 GMT\r\nCache-Control: no-cache, must-revalidate, max-age=0, no-store, private\r\nReferrer-Policy: strict-origin-when-cross-origin\r\nX-Frame-Options: SAMEORIGIN\r\nContent-Security-Policy: frame-ancestors 'self';\r\nContent-Type: application/json; charset=UTF-8\r\nContent-Length: 48\r\n\r\n{\"wp-auth-check\":false,\"server_time\":1796066463}",
      "response_received": true,
      "response_size": 526,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-admin/admin-ajax.php"
    },
    {
      "artifact_error": null,
      "body_size": 1,
      "duration_ms": 37,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-admin/admin-ajax.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /wp-admin/admin-ajax.php HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 17\r\n\r\naction=rest-nonce",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 176,
      "request_truncated": false,
      "response": "HTTP/1.1 400 Bad Request\r\nDate: Mon, 30 Nov 2026 19:21:03 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nX-Content-Type-Options: nosniff\r\nExpires: Wed, 11 Jan 1984 05:00:00 GMT\r\nCache-Control: no-cache, must-revalidate, max-age=0, no-store, private\r\nReferrer-Policy: strict-origin-when-cross-origin\r\nX-Frame-Options: SAMEORIGIN\r\nContent-Security-Policy: frame-ancestors 'self';\r\nConnection: close\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 1\r\n\r\n0",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-543489585.txt",
      "response_preview": "HTTP/1.1 400 Bad Request\r\nDate: Mon, 30 Nov 2026 19:21:03 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nX-Content-Type-Options: nosniff\r\nExpires: Wed, 11 Jan 1984 05:00:00 GMT\r\nCache-Control: no-cache, must-revalidate, max-age=0, no-store, private\r\nReferrer-Policy: strict-origin-when-cross-origin\r\nX-Frame-Options: SAMEORIGIN\r\nContent-Security-Policy: frame-ancestors 'self';\r\nConnection: close\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 1\r\n\r\n0",
      "response_received": true,
      "response_size": 499,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-admin/admin-ajax.php"
    },
    {
      "artifact_error": null,
      "body_size": 1,
      "duration_ms": 82,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-admin/admin-ajax.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /wp-admin/admin-ajax.php HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 19\r\n\r\naction=oembed-cache",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 178,
      "request_truncated": false,
      "response": "HTTP/1.1 400 Bad Request\r\nDate: Mon, 30 Nov 2026 19:21:03 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nX-Content-Type-Options: nosniff\r\nExpires: Wed, 11 Jan 1984 05:00:00 GMT\r\nCache-Control: no-cache, must-revalidate, max-age=0, no-store, private\r\nReferrer-Policy: strict-origin-when-cross-origin\r\nX-Frame-Options: SAMEORIGIN\r\nContent-Security-Policy: frame-ancestors 'self';\r\nConnection: close\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 1\r\n\r\n0",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1072111148.txt",
      "response_preview": "HTTP/1.1 400 Bad Request\r\nDate: Mon, 30 Nov 2026 19:21:03 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nX-Content-Type-Options: nosniff\r\nExpires: Wed, 11 Jan 1984 05:00:00 GMT\r\nCache-Control: no-cache, must-revalidate, max-age=0, no-store, private\r\nReferrer-Policy: strict-origin-when-cross-origin\r\nX-Frame-Options: SAMEORIGIN\r\nContent-Security-Policy: frame-ancestors 'self';\r\nConnection: close\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 1\r\n\r\n0",
      "response_received": true,
      "response_size": 499,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-admin/admin-ajax.php"
    },
    {
      "artifact_error": null,
      "body_size": 1,
      "duration_ms": 71,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-admin/admin-ajax.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /wp-admin/admin-ajax.php HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 17\r\n\r\naction=fetch-list",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 176,
      "request_truncated": false,
      "response": "HTTP/1.1 400 Bad Request\r\nDate: Mon, 30 Nov 2026 19:21:03 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nX-Content-Type-Options: nosniff\r\nExpires: Wed, 11 Jan 1984 05:00:00 GMT\r\nCache-Control: no-cache, must-revalidate, max-age=0, no-store, private\r\nReferrer-Policy: strict-origin-when-cross-origin\r\nX-Frame-Options: SAMEORIGIN\r\nContent-Security-Policy: frame-ancestors 'self';\r\nConnection: close\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 1\r\n\r\n0",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1374544438.txt",
      "response_preview": "HTTP/1.1 400 Bad Request\r\nDate: Mon, 30 Nov 2026 19:21:03 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nX-Content-Type-Options: nosniff\r\nExpires: Wed, 11 Jan 1984 05:00:00 GMT\r\nCache-Control: no-cache, must-revalidate, max-age=0, no-store, private\r\nReferrer-Policy: strict-origin-when-cross-origin\r\nX-Frame-Options: SAMEORIGIN\r\nContent-Security-Policy: frame-ancestors 'self';\r\nConnection: close\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 1\r\n\r\n0",
      "response_received": true,
      "response_size": 499,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-admin/admin-ajax.php"
    },
    {
      "artifact_error": null,
      "body_size": 1,
      "duration_ms": 53,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-admin/admin-ajax.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /wp-admin/admin-ajax.php HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 19\r\n\r\naction=wp-link-ajax",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 178,
      "request_truncated": false,
      "response": "HTTP/1.1 400 Bad Request\r\nDate: Mon, 30 Nov 2026 19:21:03 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nX-Content-Type-Options: nosniff\r\nExpires: Wed, 11 Jan 1984 05:00:00 GMT\r\nCache-Control: no-cache, must-revalidate, max-age=0, no-store, private\r\nReferrer-Policy: strict-origin-when-cross-origin\r\nX-Frame-Options: SAMEORIGIN\r\nContent-Security-Policy: frame-ancestors 'self';\r\nConnection: close\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 1\r\n\r\n0",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4262369501.txt",
      "response_preview": "HTTP/1.1 400 Bad Request\r\nDate: Mon, 30 Nov 2026 19:21:03 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nX-Content-Type-Options: nosniff\r\nExpires: Wed, 11 Jan 1984 05:00:00 GMT\r\nCache-Control: no-cache, must-revalidate, max-age=0, no-store, private\r\nReferrer-Policy: strict-origin-when-cross-origin\r\nX-Frame-Options: SAMEORIGIN\r\nContent-Security-Policy: frame-ancestors 'self';\r\nConnection: close\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 1\r\n\r\n0",
      "response_received": true,
      "response_size": 499,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-admin/admin-ajax.php"
    },
    {
      "artifact_error": null,
      "body_size": 1,
      "duration_ms": 59,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-admin/admin-ajax.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /wp-admin/admin-ajax.php HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 24\r\n\r\naction=query-attachments",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 183,
      "request_truncated": false,
      "response": "HTTP/1.1 400 Bad Request\r\nDate: Mon, 30 Nov 2026 19:21:03 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nX-Content-Type-Options: nosniff\r\nExpires: Wed, 11 Jan 1984 05:00:00 GMT\r\nCache-Control: no-cache, must-revalidate, max-age=0, no-store, private\r\nReferrer-Policy: strict-origin-when-cross-origin\r\nX-Frame-Options: SAMEORIGIN\r\nContent-Security-Policy: frame-ancestors 'self';\r\nConnection: close\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 1\r\n\r\n0",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-618434371.txt",
      "response_preview": "HTTP/1.1 400 Bad Request\r\nDate: Mon, 30 Nov 2026 19:21:03 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nX-Content-Type-Options: nosniff\r\nExpires: Wed, 11 Jan 1984 05:00:00 GMT\r\nCache-Control: no-cache, must-revalidate, max-age=0, no-store, private\r\nReferrer-Policy: strict-origin-when-cross-origin\r\nX-Frame-Options: SAMEORIGIN\r\nContent-Security-Policy: frame-ancestors 'self';\r\nConnection: close\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 1\r\n\r\n0",
      "response_received": true,
      "response_size": 499,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-admin/admin-ajax.php"
    },
    {
      "artifact_error": null,
      "body_size": 1,
      "duration_ms": 40,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-admin/admin-ajax.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /wp-admin/admin-ajax.php HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 30\r\n\r\naction=get-post-thumbnail-html",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 189,
      "request_truncated": false,
      "response": "HTTP/1.1 400 Bad Request\r\nDate: Mon, 30 Nov 2026 19:21:03 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nX-Content-Type-Options: nosniff\r\nExpires: Wed, 11 Jan 1984 05:00:00 GMT\r\nCache-Control: no-cache, must-revalidate, max-age=0, no-store, private\r\nReferrer-Policy: strict-origin-when-cross-origin\r\nX-Frame-Options: SAMEORIGIN\r\nContent-Security-Policy: frame-ancestors 'self';\r\nConnection: close\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 1\r\n\r\n0",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1648203601.txt",
      "response_preview": "HTTP/1.1 400 Bad Request\r\nDate: Mon, 30 Nov 2026 19:21:03 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nX-Content-Type-Options: nosniff\r\nExpires: Wed, 11 Jan 1984 05:00:00 GMT\r\nCache-Control: no-cache, must-revalidate, max-age=0, no-store, private\r\nReferrer-Policy: strict-origin-when-cross-origin\r\nX-Frame-Options: SAMEORIGIN\r\nContent-Security-Policy: frame-ancestors 'self';\r\nConnection: close\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 1\r\n\r\n0",
      "response_received": true,
      "response_size": 499,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-admin/admin-ajax.php"
    },
    {
      "artifact_error": null,
      "body_size": 1,
      "duration_ms": 46,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 8,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-admin/admin-ajax.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /wp-admin/admin-ajax.php HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 23\r\n\r\naction=sample-permalink",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 182,
      "request_truncated": false,
      "response": "HTTP/1.1 400 Bad Request\r\nDate: Mon, 30 Nov 2026 19:21:03 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nX-Content-Type-Options: nosniff\r\nExpires: Wed, 11 Jan 1984 05:00:00 GMT\r\nCache-Control: no-cache, must-revalidate, max-age=0, no-store, private\r\nReferrer-Policy: strict-origin-when-cross-origin\r\nX-Frame-Options: SAMEORIGIN\r\nContent-Security-Policy: frame-ancestors 'self';\r\nConnection: close\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 1\r\n\r\n0",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1551663585.txt",
      "response_preview": "HTTP/1.1 400 Bad Request\r\nDate: Mon, 30 Nov 2026 19:21:03 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nX-Content-Type-Options: nosniff\r\nExpires: Wed, 11 Jan 1984 05:00:00 GMT\r\nCache-Control: no-cache, must-revalidate, max-age=0, no-store, private\r\nReferrer-Policy: strict-origin-when-cross-origin\r\nX-Frame-Options: SAMEORIGIN\r\nContent-Security-Policy: frame-ancestors 'self';\r\nConnection: close\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 1\r\n\r\n0",
      "response_received": true,
      "response_size": 499,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-admin/admin-ajax.php"
    },
    {
      "artifact_error": null,
      "body_size": 1,
      "duration_ms": 48,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 9,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-admin/admin-ajax.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /wp-admin/admin-ajax.php HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 26\r\n\r\naction=wp-compression-test",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 185,
      "request_truncated": false,
      "response": "HTTP/1.1 400 Bad Request\r\nDate: Mon, 30 Nov 2026 19:21:03 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nX-Content-Type-Options: nosniff\r\nExpires: Wed, 11 Jan 1984 05:00:00 GMT\r\nCache-Control: no-cache, must-revalidate, max-age=0, no-store, private\r\nReferrer-Policy: strict-origin-when-cross-origin\r\nX-Frame-Options: SAMEORIGIN\r\nContent-Security-Policy: frame-ancestors 'self';\r\nConnection: close\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 1\r\n\r\n0",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1457406898.txt",
      "response_preview": "HTTP/1.1 400 Bad Request\r\nDate: Mon, 30 Nov 2026 19:21:03 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nX-Content-Type-Options: nosniff\r\nExpires: Wed, 11 Jan 1984 05:00:00 GMT\r\nCache-Control: no-cache, must-revalidate, max-age=0, no-store, private\r\nReferrer-Policy: strict-origin-when-cross-origin\r\nX-Frame-Options: SAMEORIGIN\r\nContent-Security-Policy: frame-ancestors 'self';\r\nConnection: close\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 1\r\n\r\n0",
      "response_received": true,
      "response_size": 499,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-admin/admin-ajax.php"
    },
    {
      "artifact_error": null,
      "body_size": 1,
      "duration_ms": 48,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 10,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-admin/admin-ajax.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /wp-admin/admin-ajax.php HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 19\r\n\r\naction=get-comments",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 178,
      "request_truncated": false,
      "response": "HTTP/1.1 400 Bad Request\r\nDate: Mon, 30 Nov 2026 19:21:03 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nX-Content-Type-Options: nosniff\r\nExpires: Wed, 11 Jan 1984 05:00:00 GMT\r\nCache-Control: no-cache, must-revalidate, max-age=0, no-store, private\r\nReferrer-Policy: strict-origin-when-cross-origin\r\nX-Frame-Options: SAMEORIGIN\r\nContent-Security-Policy: frame-ancestors 'self';\r\nConnection: close\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 1\r\n\r\n0",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2198721496.txt",
      "response_preview": "HTTP/1.1 400 Bad Request\r\nDate: Mon, 30 Nov 2026 19:21:03 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nX-Content-Type-Options: nosniff\r\nExpires: Wed, 11 Jan 1984 05:00:00 GMT\r\nCache-Control: no-cache, must-revalidate, max-age=0, no-store, private\r\nReferrer-Policy: strict-origin-when-cross-origin

... [truncated 62337 tokens, 221720 bytes and 4206 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

olicy: strict-origin-when-cross-origin
X-Frame-Options: SAMEORIGIN
Content-Security-Policy: frame-ancestors 'self';
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 1

0

--- Request #31 ---
URL: http://127.0.0.1:32828/wp-admin/admin-ajax.php
Path: /wp-admin/admin-ajax.php
HTTPS: false
Status: 400
Size: 1 bytes
Duration: 53ms
request #31 packet (preview):
POST /wp-admin/admin-ajax.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0
Content-Type: application/x-www-form-urlencoded
Content-Length: 21

action=get-media-item
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1822307073.txt
Response:
HTTP/1.1 400 Bad Request
Date: Mon, 30 Nov 2026 19:21:03 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
X-Content-Type-Options: nosniff
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
Referrer-Policy: strict-origin-when-cross-origin
X-Frame-Options: SAMEORIGIN
Content-Security-Policy: frame-ancestors 'self';
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 1

0

--- Request #32 ---
URL: http://127.0.0.1:32828/wp-admin/admin-ajax.php
Path: /wp-admin/admin-ajax.php
HTTPS: false
Status: 400
Size: 1 bytes
Duration: 40ms
request #32 packet (preview):
POST /wp-admin/admin-ajax.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0
Content-Type: application/x-www-form-urlencoded
Content-Length: 24

action=dashboard-widgets
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1637489800.txt
Response:
HTTP/1.1 400 Bad Request
Date: Mon, 30 Nov 2026 19:21:03 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
X-Content-Type-Options: nosniff
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
Referrer-Policy: strict-origin-when-cross-origin
X-Frame-Options: SAMEORIGIN
Content-Security-Policy: frame-ancestors 'self';
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 1

0

--- Request #33 ---
URL: http://127.0.0.1:32828/wp-admin/admin-ajax.php
Path: /wp-admin/admin-ajax.php
HTTPS: false
Status: 400
Size: 1 bytes
Duration: 35ms
request #33 packet (preview):
POST /wp-admin/admin-ajax.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0
Content-Type: application/x-www-form-urlencoded
Content-Length: 18

action=save-widget
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-440255285.txt
Response:
HTTP/1.1 400 Bad Request
Date: Mon, 30 Nov 2026 19:21:03 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
X-Content-Type-Options: nosniff
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
Referrer-Policy: strict-origin-when-cross-origin
X-Frame-Options: SAMEORIGIN
Content-Security-Policy: frame-ancestors 'self';
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 1

0

--- Request #34 ---
URL: http://127.0.0.1:32828/wp-admin/admin-ajax.php
Path: /wp-admin/admin-ajax.php
HTTPS: false
Status: 400
Size: 1 bytes
Duration: 51ms
request #34 packet (preview):
POST /wp-admin/admin-ajax.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0
Content-Type: application/x-www-form-urlencoded
Content-Length: 21

action=get-site-icons
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-796996136.txt
Response:
HTTP/1.1 400 Bad Request
Date: Mon, 30 Nov 2026 19:21:03 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
X-Content-Type-Options: nosniff
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
Referrer-Policy: strict-origin-when-cross-origin
X-Frame-Options: SAMEORIGIN
Content-Security-Policy: frame-ancestors 'self';
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 1

0

--- Request #35 ---
URL: http://127.0.0.1:32828/wp-admin/admin-ajax.php
Path: /wp-admin/admin-ajax.php
HTTPS: false
Status: 400
Size: 1 bytes
Duration: 43ms
request #35 packet (preview):
POST /wp-admin/admin-ajax.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0
Content-Type: application/x-www-form-urlencoded
Content-Length: 15

action=test_url
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4018534985.txt
Response:
HTTP/1.1 400 Bad Request
Date: Mon, 30 Nov 2026 19:21:03 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
X-Content-Type-Options: nosniff
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
Referrer-Policy: strict-origin-when-cross-origin
X-Frame-Options: SAMEORIGIN
Content-Security-Policy: frame-ancestors 'self';
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 1

0

--- Request #36 ---
URL: http://127.0.0.1:32828/wp-admin/admin-ajax.php
Path: /wp-admin/admin-ajax.php
HTTPS: false
Status: 400
Size: 1 bytes
Duration: 48ms
request #36 packet (preview):
POST /wp-admin/admin-ajax.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0
Content-Type: application/x-www-form-urlencoded
Content-Length: 19

action=get-comments
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1926974987.txt
Response:
HTTP/1.1 400 Bad Request
Date: Mon, 30 Nov 2026 19:21:03 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
X-Content-Type-Options: nosniff
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
Referrer-Policy: strict-origin-when-cross-origin
X-Frame-Options: SAMEORIGIN
Content-Security-Policy: frame-ancestors 'self';
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 1

0

--- Request #37 ---
URL: http://127.0.0.1:32828/wp-admin/admin-ajax.php
Path: /wp-admin/admin-ajax.php
HTTPS: false
Status: 400
Size: 1 bytes
Duration: 44ms
request #37 packet (preview):
POST /wp-admin/admin-ajax.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0
Content-Type: application/x-www-form-urlencoded
Content-Length: 22

action=wp-link-preview
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2742922563.txt
Response:
HTTP/1.1 400 Bad Request
Date: Mon, 30 Nov 2026 19:21:03 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
X-Content-Type-Options: nosniff
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
Referrer-Policy: strict-origin-when-cross-origin
X-Frame-Options: SAMEORIGIN
Content-Security-Policy: frame-ancestors 'self';
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 1

0

--- Request #38 ---
URL: http://127.0.0.1:32828/wp-admin/admin-ajax.php
Path: /wp-admin/admin-ajax.php
HTTPS: false
Status: 400
Size: 1 bytes
Duration: 30ms
request #38 packet (preview):
POST /wp-admin/admin-ajax.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0
Content-Type: application/x-www-form-urlencoded
Content-Length: 21

action=wp-link-search
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1519418362.txt
Response:
HTTP/1.1 400 Bad Request
Date: Mon, 30 Nov 2026 19:21:03 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
X-Content-Type-Options: nosniff
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
Referrer-Policy: strict-origin-when-cross-origin
X-Frame-Options: SAMEORIGIN
Content-Security-Policy: frame-ancestors 'self';
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 1

0

--- Request #39 ---
URL: http://127.0.0.1:32828/wp-admin/admin-ajax.php
Path: /wp-admin/admin-ajax.php
HTTPS: false
Status: 400
Size: 1 bytes
Duration: 41ms
request #39 packet (preview):
POST /wp-admin/admin-ajax.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0
Content-Type: application/x-www-form-urlencoded
Content-Length: 21

action=wp-link-dialog
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1877858794.txt
Response:
HTTP/1.1 400 Bad Request
Date: Mon, 30 Nov 2026 19:21:03 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
X-Content-Type-Options: nosniff
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
Referrer-Policy: strict-origin-when-cross-origin
X-Frame-Options: SAMEORIGIN
Content-Security-Policy: frame-ancestors 'self';
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 1

0

--- Request #40 ---
URL: http://127.0.0.1:32828/wp-admin/admin-ajax.php
Path: /wp-admin/admin-ajax.php
HTTPS: false
Status: 400
Size: 1 bytes
Duration: 28ms
request #40 packet (preview):
POST /wp-admin/admin-ajax.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0
Content-Type: application/x-www-form-urlencoded
Content-Length: 20

action=get-post-diff
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1961840665.txt
Response:
HTTP/1.1 400 Bad Request
Date: Mon, 30 Nov 2026 19:21:03 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
X-Content-Type-Options: nosniff
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
Referrer-Policy: strict-origin-when-cross-origin
X-Frame-Options: SAMEORIGIN
Content-Security-Policy: frame-ancestors 'self';
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 1

0

--- Request #41 ---
URL: http://127.0.0.1:32828/wp-admin/admin-ajax.php
Path: /wp-admin/admin-ajax.php
HTTPS: false
Status: 400
Size: 1 bytes
Duration: 39ms
request #41 packet (preview):
POST /wp-admin/admin-ajax.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0
Content-Type: application/x-www-form-urlencoded
Content-Length: 23

action=get-locked-posts
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1146189857.txt
Response:
HTTP/1.1 400 Bad Request
Date: Mon, 30 Nov 2026 19:21:03 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
X-Content-Type-Options: nosniff
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
Referrer-Policy: strict-origin-when-cross-origin
X-Frame-Options: SAMEORIGIN
Content-Security-Policy: frame-ancestors 'self';
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 1

0

--- Request #42 ---
URL: http://127.0.0.1:32828/wp-admin/admin-ajax.php
Path: /wp-admin/admin-ajax.php
HTTPS: false
Status: 400
Size: 1 bytes
Duration: 39ms
request #42 packet (preview):
POST /wp-admin/admin-ajax.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0
Content-Type: application/x-www-form-urlencoded
Content-Length: 30

action=dashboard-widgets-order
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-311074717.txt
Response:
HTTP/1.1 400 Bad Request
Date: Mon, 30 Nov 2026 19:21:03 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
X-Content-Type-Options: nosniff
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
Referrer-Policy: strict-origin-when-cross-origin
X-Frame-Options: SAMEORIGIN
Content-Security-Policy: frame-ancestors 'self';
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 1

0

--- Request #43 ---
URL: http://127.0.0.1:32828/wp-admin/admin-ajax.php
Path: /wp-admin/admin-ajax.php
HTTPS: false
Status: 400
Size: 1 bytes
Duration: 39ms
request #43 packet (preview):
POST /wp-admin/admin-ajax.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0
Content-Type: application/x-www-form-urlencoded
Content-Length: 18

action=unset-thumb
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4068953842.txt
Response:
HTTP/1.1 400 Bad Request
Date: Mon, 30 Nov 2026 19:21:03 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
X-Content-Type-Options: nosniff
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
Referrer-Policy: strict-origin-when-cross-origin
X-Frame-Options: SAMEORIGIN
Content-Security-Policy: frame-ancestors 'self';
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 1

0

--- Request #44 ---
URL: http://127.0.0.1:32828/wp-admin/admin-ajax.php
Path: /wp-admin/admin-ajax.php
HTTPS: false
Status: 400
Size: 1 bytes
Duration: 57ms
request #44 packet (preview):
POST /wp-admin/admin-ajax.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0
Content-Type: application/x-www-form-urlencoded
Content-Length: 20

action=get-thumbnail
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2073572174.txt
Response:
HTTP/1.1 400 Bad Request
Date: Mon, 30 Nov 2026 19:21:03 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
X-Content-Type-Options: nosniff
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
Referrer-Policy: strict-origin-when-cross-origin
X-Frame-Options: SAMEORIGIN
Content-Security-Policy: frame-ancestors 'self';
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 1

0

--- Request #45 ---
URL: http://127.0.0.1:32828/wp-admin/admin-ajax.php
Path: /wp-admin/admin-ajax.php
HTTPS: false
Status: 400
Size: 1 bytes
Duration: 41ms
request #45 packet (preview):
POST /wp-admin/admin-ajax.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0
Content-Type: application/x-www-form-urlencoded
Content-Length: 20

action=set-thumbnail
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2888064393.txt
Response:
HTTP/1.1 400 Bad Request
Date: Mon, 30 Nov 2026 19:21:03 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
X-Content-Type-Options: nosniff
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
Referrer-Policy: strict-origin-when-cross-origin
X-Frame-Options: SAMEORIGIN
Content-Security-Policy: frame-ancestors 'self';
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 1

0

--- Request #46 ---
URL: http://127.0.0.1:32828/wp-admin/admin-ajax.php
Path: /wp-admin/admin-ajax.php
HTTPS: false
Status: 400
Size: 1 bytes
Duration: 42ms
request #46 packet (preview):
POST /wp-admin/admin-ajax.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0
Content-Type: application/x-www-form-urlencoded
Content-Length: 20

action=get-revisions
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1258161200.txt
Response:
HTTP/1.1 400 Bad Request
Date: Mon, 30 Nov 2026 19:21:03 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
X-Content-Type-Options: nosniff
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
Referrer-Policy: strict-origin-when-cross-origin
X-Frame-Options: SAMEORIGIN
Content-Security-Policy: frame-ancestors 'self';
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 1

0

--- Request #47 ---
URL: http://127.0.0.1:32828/wp-admin/admin-ajax.php
Path: /wp-admin/admin-ajax.php
HTTPS: false
Status: 400
Size: 1 bytes
Duration: 33ms
request #47 packet (preview):
POST /wp-admin/admin-ajax.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0
Content-Type: application/x-www-form-urlencoded
Content-Length: 23

action=restore-revision
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1091328563.txt
Response:
HTTP/1.1 400 Bad Request
Date: Mon, 30 Nov 2026 19:21:03 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
X-Content-Type-Options: nosniff
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
Referrer-Policy: strict-origin-when-cross-origin
X-Frame-Options: SAMEORIGIN
Content-Security-Policy: frame-ancestors 'self';
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 1

0

--- Request #48 ---
URL: http://127.0.0.1:32828/wp-admin/admin-ajax.php
Path: /wp-admin/admin-ajax.php
HTTPS: false
Status: 400
Size: 1 bytes
Duration: 60ms
request #48 packet (preview):
POST /wp-admin/admin-ajax.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0
Content-Type: application/x-www-form-urlencoded
Content-Length: 18

action=delete-post
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2417700721.txt
Response:
HTTP/1.1 400 Bad Request
Date: Mon, 30 Nov 2026 19:21:03 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
X-Content-Type-Options: nosniff
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
Referrer-Policy: strict-origin-when-cross-origin
X-Frame-Options: SAMEORIGIN
Content-Security-Policy: frame-ancestors 'self';
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 1

0

--- Request #49 ---
URL: http://127.0.0.1:32828/wp-admin/admin-ajax.php
Path: /wp-admin/admin-ajax.php
HTTPS: false
Status: 400
Size: 1 bytes
Duration: 43ms
request #49 packet (preview):
POST /wp-admin/admin-ajax.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0
Content-Type: application/x-www-form-urlencoded
Content-Length: 15

action=get-post
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4031156491.txt
Response:
HTTP/1.1 400 Bad Request
Date: Mon, 30 Nov 2026 19:21:03 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
X-Content-Type-Options: nosniff
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
Referrer-Policy: strict-origin-when-cross-origin
X-Frame-Options: SAMEORIGIN
Content-Security-Policy: frame-ancestors 'self';
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 1

0

--- Request #50 ---
URL: http://127.0.0.1:32828/wp-admin/admin-ajax.php
Path: /wp-admin/admin-ajax.php
HTTPS: false
Status: 400
Size: 1 bytes
Duration: 48ms
request #50 packet (preview):
POST /wp-admin/admin-ajax.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0
Content-Type: application/x-www-form-urlencoded
Content-Length: 16

action=save-post
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2715434685.txt
Response:
HTTP/1.1 400 Bad Request
Date: Mon, 30 Nov 2026 19:21:03 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
X-Content-Type-Options: nosniff
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
Referrer-Policy: strict-origin-when-cross-origin
X-Frame-Options: SAMEORIGIN
Content-Security-Policy: frame-ancestors 'self';
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 1

0

--- Request #51 ---
URL: http://127.0.0.1:32828/wp-admin/admin-ajax.php
Path: /wp-admin/admin-ajax.php
HTTPS: false
Status: 400
Size: 1 bytes
Duration: 57ms
request #51 packet (preview):
POST /wp-admin/admin-ajax.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0
Content-Type: application/x-www-form-urlencoded
Content-Length: 29

action=save-custom-attachment
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2989209466.txt
Response:
HTTP/1.1 400 Bad Request
Date: Mon, 30 Nov 2026 19:21:03 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
X-Content-Type-Options: nosniff
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
Referrer-Policy: strict-origin-when-cross-origin
X-Frame-Options: SAMEORIGIN
Content-Security-Policy: frame-ancestors 'self';
Connection: close
Content-Type: text/html; charset=UTF-8
[info] ... (output truncated at 50000 bytes, see full results in saved file)
[info] multi-packet summary: requests=70, sent=70, responses=70, filtered=0, errors=0, status=map[200:1 400:69]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/81_do_http_request_adminajax_enum_retry/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/81_do_http_request_adminajax_enum_retry/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/81_do_http_request_adminajax_enum_retry/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/81_do_http_request_adminajax_enum_retry/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/81_do_http_request_adminajax_enum_retry/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/81_do_http_request_adminajax_enum_retry/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/81_do_http_request_adminajax_enum_retry/manifest.json)

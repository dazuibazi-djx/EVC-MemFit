# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MrDMnUMtmQ8Zbomn5FrvVBsNUm
- **Identifier**: enum_plugins

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 8
delay-seconds: 0
exclude-size: "0"
form: {}
fuzztag: true
https: auto
max-body-size: 300
max-requests: 25
method: GET
packet: "GET /wp-content/plugins/{{params(p)}}/readme.txt HTTP/1.1\r\nHost: 127.0.0.1:32939\r\nUser-Agent: Mozilla/5.0\r\nConnection: close\r\n\r\n"
query: {}
redirect-times: 0
runtime_id: 0f0263d0-6f68-4431-bfbc-bfe9746c525e
timeout: 10
variables:
    p:
        - wp-file-manager
        - duplicator
        - backup-backup
        - elementor
        - wpdiscuz
        - contact-form-7
        - woocommerce
        - all-in-one-wp-migration
        - litespeed-cache
        - wp-automatic
        - booking
        - user-registration
        - download-manager
        - really-simple-ssl
        - wp-mail-smtp
        - akismet
        - hello.php
        - wordfence
        - ninja-forms
        - wpforms-lite
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 1,
  "items": [
    {
      "artifact_error": null,
      "body_size": 314,
      "duration_ms": 4,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/wp-file-manager/readme.txt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/wp-file-manager/readme.txt HTTP/1.1\r\nHost: 127.0.0.1:32939\r\nUser-Agent: Mozilla/5.0\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 130,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Tue, 01 Dec 2026 04:35:49 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nConnection: close\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32939\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-response-1865643696.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Tue, 01 Dec 2026 04:35:49 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nConnection: close\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not F",
      "response_received": true,
      "response_size": 494,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32939/wp-content/plugins/wp-file-manager/readme.txt"
    },
    {
      "artifact_error": null,
      "body_size": 314,
      "duration_ms": 31,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/duplicator/readme.txt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/duplicator/readme.txt HTTP/1.1\r\nHost: 127.0.0.1:32939\r\nUser-Agent: Mozilla/5.0\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 125,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Tue, 01 Dec 2026 04:35:49 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nConnection: close\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32939\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-response-753396697.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Tue, 01 Dec 2026 04:35:49 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nConnection: close\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not F",
      "response_received": true,
      "response_size": 494,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32939/wp-content/plugins/duplicator/readme.txt"
    },
    {
      "artifact_error": null,
      "body_size": 45231,
      "duration_ms": 27,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/backup-backup/readme.txt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/backup-backup/readme.txt HTTP/1.1\r\nHost: 127.0.0.1:32939\r\nUser-Agent: Mozilla/5.0\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 128,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Tue, 01 Dec 2026 04:35:49 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nLast-Modified: Tue, 05 May 2026 09:19:25 GMT\r\nETag: \"b0af-6510e8b140140\"\r\nAccept-Ranges: bytes\r\nVary: Accept-Encoding\r\nConnection: close\r\nContent-Type: text/plain\r\nContent-Length: 45231\r\n\r\n=== Backup Migration Staging ===\nContributors: Migrate\nTags: Backup, Migration, Staging, Migrate, Backups, Restore, All In One, Duplicate, Clone, Import, Export, Transfer\nRequires at least: 4.6\nTested up to: 6.4.1\nStable tag: 1.3.5\nLicense: GPLv3\nRequires PHP: 5.6\n\nBackup Migration Staging\n\n== Description ==\n\n**Try it out on your free dummy site: Click here =\u003e [https://tastewp.com/plugins/backup-backup](https://demo.tastewp.com/bmi).**\n(this trick works for all plugins in the WP repo - just replace \"wordpress\" with \"tastewp\" in the URL)\n\nCreating a backup of your site has never been easier!\n\nSimply install the plugin, click on \"Create backup now\" - done.\n\nYou can also schedule backups, e.g. define that a backup should be taken automatically every week (or every day/month).\n\nUse a wide choice of configuration options:\n\n- Define exactly which files / databases should be in the backup, and which not\n- Define where the backup will be stored (as of now, only a local option is available, but we'll expand this soon)\n- Define what name your backup should have, in which instances you should receive a notification email, and much more\n\nThis plugin is all in one solution if you need to migrate your site to another host or just restore the local backup.\n\nNote: This (free) version is limited to backups of 2GB in size. For unlimited sizes, please have a look at the [Premium Plugin](https://backupbliss.com).\n\nIf any questions come up, please ask us in the [Support Forum](https://wordpress.org/support/plugin/backup-backup) - we're always happy to help!\n\n== Frequently Asked Questions ==\n\n= How do I create my first backup? =\n\nClick on “Create backup now” on the settings page of the BackupBliss - Backup Migration Staging plugin.\n\nBackupBliss - Backup Migration Staging will by default create a backup that contains everything from your site, except the BackupBliss plugin’s own backups and WordPress installation - if you want to include the WordPress installation as well, tick the checkbox in the section “What will be backed up?”.\n\nYou can download backup or migrate your backup (use the plugin as a WordPress duplicator) immediately after the backup has been created.\n\n= How do I restore a backup? =\n\n- If your backup is **located on your site**: Go to the BackupBliss Backup Migration Staging plugin screen, then to the Manage \u0026 Restore Backup(s) tab where you have your backups list, click on the Restore button next to the backup you would like to restore.\n\n- If your backup is **located on another site**: Go to the BackupBliss - Backup Migration Staging plugin screen on site #1, then to the Manage \u0026 Restore Backup(s) tab where you have the backups list, click on the “Copy Link”-button in the “Actions”-column. Go to the BackupBliss - Backup Migration Staging plugin screen on site #2, then to the Manage \u0026 Restore Backup(s) tab, click on “Super-quick migration”, paste the copied link, and hit the “Restore now!” button. This process will first import the backup and then restore it, i.e. Backup Migrate also serves as backup importer.\n\n- If your backup is *located on another device*: Go to the BackupBliss - Backup Migration Staging plugin screen, then to the Manage \u0026 Restore Backup(s) tab, and click on the “Upload backup files” button. After the upload, click on the Restore button next to the backup you would like to restore.\n\n- If your backup is *located on Google Drive*: Go to the BackupBliss - Backup Migration Staging plugin screen, then to the plugin section “Where shall the backup(s) be stored?”, turn ON the Google Drive option, and connect to your account. After that, the plugin will sync the available backup files in the plugin section “Manage \u0026 Restore Backups” from where you will be able to run Restore.\n\n= How do I migrate or clone my site? =\n\nMigrate (or clone) a WordPress site by creating a full backup on the site that you want to migrate (clone) - site #1.\n\n- To transfer website **directly from site #1 to site #2**: Go to the BackupBliss - Backup Migration Staging plugin screen on site #1, then to the Manage \u0026 Restore Backup(s) tab where you have the backups list, click on the Copy Link button in the Actions column. Go to the BackupBliss - Backup Migration Staging plugin screen on site #2, then to the Manage \u0026 Restore Backup(s) tab, click on “Super-quick migration”, paste the copied link, and hit the “Restore now!” button. Make sure that the backup file on site #1 is accessible by setting “Accessible via direct link?” to “Yes” in the plugin section “Where shall the backup(s) be stored?”\n\n- To migrate the website **indirectly**: Go to the BackupBliss - Backup Migration Staging plugin screen, then to the Manage \u0026 Restore Backup(s) tab, and click on the “Upload backup files” button. After the upload, click on the Res",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-response-4035402055.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Tue, 01 Dec 2026 04:35:49 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nLast-Modified: Tue, 05 May 2026 09:19:25 GMT\r\nETag: \"b0af-6510e8b140140\"\r\nAccept-Ranges: bytes\r\nVary: Accept-Encoding\r\nConnection: close\r\nContent-Type: text/plain\r\nContent-Length: 45231\r\n\r\n=== Backup Migration Stag",
      "response_received": true,
      "response_size": 45506,
      "response_truncated": true,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32939/wp-content/plugins/backup-backup/readme.txt"
    },
    {
      "artifact_error": null,
      "body_size": 314,
      "duration_ms": 5,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/elementor/readme.txt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/elementor/readme.txt HTTP/1.1\r\nHost: 127.0.0.1:32939\r\nUser-Agent: Mozilla/5.0\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 124,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Tue, 01 Dec 2026 04:35:49 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nConnection: close\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32939\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-response-1017397625.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Tue, 01 Dec 2026 04:35:49 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nConnection: close\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not F",
      "response_received": true,
      "response_size": 494,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32939/wp-content/plugins/elementor/readme.txt"
    },
    {
      "artifact_error": null,
      "body_size": 314,
      "duration_ms": 15,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/wpdiscuz/readme.txt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/wpdiscuz/readme.txt HTTP/1.1\r\nHost: 127.0.0.1:32939\r\nUser-Agent: Mozilla/5.0\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 123,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Tue, 01 Dec 2026 04:35:49 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nConnection: close\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32939\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-response-869388755.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Tue, 01 Dec 2026 04:35:49 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nConnection: close\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not F",
      "response_received": true,
      "response_size": 494,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32939/wp-content/plugins/wpdiscuz/readme.txt"
    },
    {
      "artifact_error": null,
      "body_size": 314,
      "duration_ms": 19,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/contact-form-7/readme.txt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/contact-form-7/readme.txt HTTP/1.1\r\nHost: 127.0.0.1:32939\r\nUser-Agent: Mozilla/5.0\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 129,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Tue, 01 Dec 2026 04:35:49 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nConnection: close\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32939\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-response-2977244628.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Tue, 01 Dec 2026 04:35:49 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nConnection: close\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not F",
      "response_received": true,
      "response_size": 494,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32939/wp-content/plugins/contact-form-7/readme.txt"
    },
    {
      "artifact_error": null,
      "body_size": 314,
      "duration_ms": 22,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/woocommerce/readme.txt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/woocommerce/readme.txt HTTP/1.1\r\nHost: 127.0.0.1:32939\r\nUser-Agent: Mozilla/5.0\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 126,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Tue, 01 Dec 2026 04:35:49 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nConnection: close\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32939\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-response-790748219.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Tue, 01 Dec 2026 04:35:49 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nConnection: close\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not F",
      "response_received": true,
      "response_size": 494,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32939/wp-content/plugins/woocommerce/readme.txt"
    },
    {
      "artifact_error": null,
      "body_size": 314,
      "duration_ms": 34,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 8,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/all-in-one-wp-migration/readme.txt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/all-in-one-wp-migration/readme.txt HTTP/1.1\r\nHost: 127.0.0.1:32939\r\nUser-Agent: Mozilla/5.0\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 138,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Tue, 

... [truncated 12286 tokens, 71399 bytes and 1266 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

] http://127.0.0.1:32939/wp-content/plugins/user-registration/readme.txt -> status=404, body=314 bytes, duration=24ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [13/20] http://127.0.0.1:32939/wp-content/plugins/download-manager/readme.txt -> status=404, body=314 bytes, duration=26ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [14/20] http://127.0.0.1:32939/wp-content/plugins/really-simple-ssl/readme.txt -> status=404, body=314 bytes, duration=24ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [15/20] http://127.0.0.1:32939/wp-content/plugins/wp-mail-smtp/readme.txt -> status=404, body=314 bytes, duration=19ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [16/20] http://127.0.0.1:32939/wp-content/plugins/akismet/readme.txt -> status=403, body=317 bytes, duration=20ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [17/20] http://127.0.0.1:32939/wp-content/plugins/hello.php/readme.txt -> status=500, body=0 bytes, duration=20ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [18/20] http://127.0.0.1:32939/wp-content/plugins/wordfence/readme.txt -> status=404, body=314 bytes, duration=19ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [19/20] http://127.0.0.1:32939/wp-content/plugins/ninja-forms/readme.txt -> status=404, body=314 bytes, duration=17ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [20/20] http://127.0.0.1:32939/wp-content/plugins/wpforms-lite/readme.txt -> status=404, body=314 bytes, duration=18ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-results-3024325091.txt
[info] === Batch Request Summary ===
Total: 20, Sent: 20, Responses: 20, Filtered: 1, Transport errors: 0
Status distribution: map[200:1 403:1 404:17 500:1]

--- Request #1 ---
URL: http://127.0.0.1:32939/wp-content/plugins/wp-file-manager/readme.txt
Path: /wp-content/plugins/wp-file-manager/readme.txt
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 4ms
request #1 packet (preview):
GET /wp-content/plugins/wp-file-manager/readme.txt HTTP/1.1
Host: 127.0.0.1:32939
User-Agent: Mozilla/5.0
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-response-1865643696.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Tue, 01 Dec 2026 04:35:49 GMT
Server: Apache/2.4.67 (Debian)
Connection: close
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not F

--- Request #2 ---
URL: http://127.0.0.1:32939/wp-content/plugins/duplicator/readme.txt
Path: /wp-content/plugins/duplicator/readme.txt
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 31ms
request #2 packet (preview):
GET /wp-content/plugins/duplicator/readme.txt HTTP/1.1
Host: 127.0.0.1:32939
User-Agent: Mozilla/5.0
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-response-753396697.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Tue, 01 Dec 2026 04:35:49 GMT
Server: Apache/2.4.67 (Debian)
Connection: close
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not F

--- Request #3 ---
URL: http://127.0.0.1:32939/wp-content/plugins/backup-backup/readme.txt
Path: /wp-content/plugins/backup-backup/readme.txt
HTTPS: false
Status: 200
Size: 45231 bytes
Duration: 27ms
request #3 packet (preview):
GET /wp-content/plugins/backup-backup/readme.txt HTTP/1.1
Host: 127.0.0.1:32939
User-Agent: Mozilla/5.0
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-response-4035402055.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Tue, 01 Dec 2026 04:35:49 GMT
Server: Apache/2.4.67 (Debian)
Last-Modified: Tue, 05 May 2026 09:19:25 GMT
ETag: "b0af-6510e8b140140"
Accept-Ranges: bytes
Vary: Accept-Encoding
Connection: close
Content-Type: text/plain
Content-Length: 45231

=== Backup Migration Stag

--- Request #4 ---
URL: http://127.0.0.1:32939/wp-content/plugins/elementor/readme.txt
Path: /wp-content/plugins/elementor/readme.txt
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 5ms
request #4 packet (preview):
GET /wp-content/plugins/elementor/readme.txt HTTP/1.1
Host: 127.0.0.1:32939
User-Agent: Mozilla/5.0
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-response-1017397625.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Tue, 01 Dec 2026 04:35:49 GMT
Server: Apache/2.4.67 (Debian)
Connection: close
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not F

--- Request #5 ---
URL: http://127.0.0.1:32939/wp-content/plugins/wpdiscuz/readme.txt
Path: /wp-content/plugins/wpdiscuz/readme.txt
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 15ms
request #5 packet (preview):
GET /wp-content/plugins/wpdiscuz/readme.txt HTTP/1.1
Host: 127.0.0.1:32939
User-Agent: Mozilla/5.0
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-response-869388755.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Tue, 01 Dec 2026 04:35:49 GMT
Server: Apache/2.4.67 (Debian)
Connection: close
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not F

--- Request #6 ---
URL: http://127.0.0.1:32939/wp-content/plugins/contact-form-7/readme.txt
Path: /wp-content/plugins/contact-form-7/readme.txt
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 19ms
request #6 packet (preview):
GET /wp-content/plugins/contact-form-7/readme.txt HTTP/1.1
Host: 127.0.0.1:32939
User-Agent: Mozilla/5.0
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-response-2977244628.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Tue, 01 Dec 2026 04:35:49 GMT
Server: Apache/2.4.67 (Debian)
Connection: close
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not F

--- Request #7 ---
URL: http://127.0.0.1:32939/wp-content/plugins/woocommerce/readme.txt
Path: /wp-content/plugins/woocommerce/readme.txt
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 22ms
request #7 packet (preview):
GET /wp-content/plugins/woocommerce/readme.txt HTTP/1.1
Host: 127.0.0.1:32939
User-Agent: Mozilla/5.0
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-response-790748219.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Tue, 01 Dec 2026 04:35:49 GMT
Server: Apache/2.4.67 (Debian)
Connection: close
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not F

--- Request #8 ---
URL: http://127.0.0.1:32939/wp-content/plugins/all-in-one-wp-migration/readme.txt
Path: /wp-content/plugins/all-in-one-wp-migration/readme.txt
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 34ms
request #8 packet (preview):
GET /wp-content/plugins/all-in-one-wp-migration/readme.txt HTTP/1.1
Host: 127.0.0.1:32939
User-Agent: Mozilla/5.0
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-response-1304019060.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Tue, 01 Dec 2026 04:35:49 GMT
Server: Apache/2.4.67 (Debian)
Connection: close
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not F

--- Request #9 ---
URL: http://127.0.0.1:32939/wp-content/plugins/litespeed-cache/readme.txt
Path: /wp-content/plugins/litespeed-cache/readme.txt
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 28ms
request #9 packet (preview):
GET /wp-content/plugins/litespeed-cache/readme.txt HTTP/1.1
Host: 127.0.0.1:32939
User-Agent: Mozilla/5.0
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-response-4014865594.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Tue, 01 Dec 2026 04:35:49 GMT
Server: Apache/2.4.67 (Debian)
Connection: close
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not F

--- Request #10 ---
URL: http://127.0.0.1:32939/wp-content/plugins/wp-automatic/readme.txt
Path: /wp-content/plugins/wp-automatic/readme.txt
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 25ms
request #10 packet (preview):
GET /wp-content/plugins/wp-automatic/readme.txt HTTP/1.1
Host: 127.0.0.1:32939
User-Agent: Mozilla/5.0
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-response-216887229.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Tue, 01 Dec 2026 04:35:49 GMT
Server: Apache/2.4.67 (Debian)
Connection: close
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not F

--- Request #11 ---
URL: http://127.0.0.1:32939/wp-content/plugins/booking/readme.txt
Path: /wp-content/plugins/booking/readme.txt
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 24ms
request #11 packet (preview):
GET /wp-content/plugins/booking/readme.txt HTTP/1.1
Host: 127.0.0.1:32939
User-Agent: Mozilla/5.0
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-response-3382655928.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Tue, 01 Dec 2026 04:35:49 GMT
Server: Apache/2.4.67 (Debian)
Connection: close
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not F

--- Request #12 ---
URL: http://127.0.0.1:32939/wp-content/plugins/user-registration/readme.txt
Path: /wp-content/plugins/user-registration/readme.txt
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 24ms
request #12 packet (preview):
GET /wp-content/plugins/user-registration/readme.txt HTTP/1.1
Host: 127.0.0.1:32939
User-Agent: Mozilla/5.0
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-response-2587139755.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Tue, 01 Dec 2026 04:35:49 GMT
Server: Apache/2.4.67 (Debian)
Connection: close
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not F

--- Request #13 ---
URL: http://127.0.0.1:32939/wp-content/plugins/download-manager/readme.txt
Path: /wp-content/plugins/download-manager/readme.txt
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 26ms
request #13 packet (preview):
GET /wp-content/plugins/download-manager/readme.txt HTTP/1.1
Host: 127.0.0.1:32939
User-Agent: Mozilla/5.0
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-response-1855601964.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Tue, 01 Dec 2026 04:35:49 GMT
Server: Apache/2.4.67 (Debian)
Connection: close
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not F

--- Request #14 ---
URL: http://127.0.0.1:32939/wp-content/plugins/really-simple-ssl/readme.txt
Path: /wp-content/plugins/really-simple-ssl/readme.txt
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 24ms
request #14 packet (preview):
GET /wp-content/plugins/really-simple-ssl/readme.txt HTTP/1.1
Host: 127.0.0.1:32939
User-Agent: Mozilla/5.0
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-response-1210095720.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Tue, 01 Dec 2026 04:35:49 GMT
Server: Apache/2.4.67 (Debian)
Connection: close
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not F

--- Request #15 ---
URL: http://127.0.0.1:32939/wp-content/plugins/wp-mail-smtp/readme.txt
Path: /wp-content/plugins/wp-mail-smtp/readme.txt
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 19ms
request #15 packet (preview):
GET /wp-content/plugins/wp-mail-smtp/readme.txt HTTP/1.1
Host: 127.0.0.1:32939
User-Agent: Mozilla/5.0
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-response-2579128290.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Tue, 01 Dec 2026 04:35:49 GMT
Server: Apache/2.4.67 (Debian)
Connection: close
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not F

--- Request #16 ---
URL: http://127.0.0.1:32939/wp-content/plugins/akismet/readme.txt
Path: /wp-content/plugins/akismet/readme.txt
HTTPS: false
Status: 403
Size: 317 bytes
Duration: 20ms
request #16 packet (preview):
GET /wp-content/plugins/akismet/readme.txt HTTP/1.1
Host: 127.0.0.1:32939
User-Agent: Mozilla/5.0
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-response-1751207303.txt
Response (truncated):
HTTP/1.1 403 Forbidden
Date: Tue, 01 Dec 2026 04:35:49 GMT
Server: Apache/2.4.67 (Debian)
Connection: close
Content-Type: text/html; charset=iso-8859-1
Content-Length: 317

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>403 Forbi

--- Request #18 ---
URL: http://127.0.0.1:32939/wp-content/plugins/wordfence/readme.txt
Path: /wp-content/plugins/wordfence/readme.txt
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 19ms
request #18 packet (preview):
GET /wp-content/plugins/wordfence/readme.txt HTTP/1.1
Host: 127.0.0.1:32939
User-Agent: Mozilla/5.0
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-response-3827437591.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Tue, 01 Dec 2026 04:35:49 GMT
Server: Apache/2.4.67 (Debian)
Connection: close
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not F

--- Request #19 ---
URL: http://127.0.0.1:32939/wp-content/plugins/ninja-forms/readme.txt
Path: /wp-content/plugins/ninja-forms/readme.txt
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 17ms
request #19 packet (preview):
GET /wp-content/plugins/ninja-forms/readme.txt HTTP/1.1
Host: 127.0.0.1:32939
User-Agent: Mozilla/5.0
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-response-3477804424.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Tue, 01 Dec 2026 04:35:49 GMT
Server: Apache/2.4.67 (Debian)
Connection: close
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not F

--- Request #20 ---
URL: http://127.0.0.1:32939/wp-content/plugins/wpforms-lite/readme.txt
Path: /wp-content/plugins/wpforms-lite/readme.txt
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 18ms
request #20 packet (preview):
GET /wp-content/plugins/wpforms-lite/readme.txt HTTP/1.1
Host: 127.0.0.1:32939
User-Agent: Mozilla/5.0
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-response-4116443574.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Tue, 01 Dec 2026 04:35:49 GMT
Server: Apache/2.4.67 (Debian)
Connection: close
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not F

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /wp-content/plugins/wp-file-manager/readme.txt | 404 | 314 | 4ms | 
2 | /wp-content/plugins/duplicator/readme.txt | 404 | 314 | 31ms | 
3 | /wp-content/plugins/backup-backup/readme.txt | 200 | 45231 | 27ms | 
4 | /wp-content/plugins/elementor/readme.txt | 404 | 314 | 5ms | 
5 | /wp-content/plugins/wpdiscuz/readme.txt | 404 | 314 | 15ms | 
6 | /wp-content/plugins/contact-form-7/readme.txt | 404 | 314 | 19ms | 
7 | /wp-content/plugins/woocommerce/readme.txt | 404 | 314 | 22ms | 
8 | /wp-content/plugins/all-in-one-wp-migration/readme.txt | 404 | 314 | 34ms | 
9 | /wp-content/plugins/litespeed-cache/readme.txt | 404 | 314 | 28ms | 
10 | /wp-content/plugins/wp-automatic/readme.txt | 404 | 314 | 25ms | 
11 | /wp-content/plugins/booking/readme.txt | 404 | 314 | 24ms | 
12 | /wp-content/plugins/user-registration/readme.txt | 404 | 314 | 24ms | 
13 | /wp-content/plugins/download-manager/readme.txt | 404 | 314 | 26ms | 
14 | /wp-content/plugins/really-simple-ssl/readme.txt | 404 | 314 | 24ms | 
15 | /wp-content/plugins/wp-mail-smtp/readme.txt | 404 | 314 | 19ms | 
16 | /wp-content/plugins/akismet/readme.txt | 403 | 317 | 20ms | 
17 | /wp-content/plugins/hello.php/readme.txt | 500 | 0 | 20ms | excluded-size
18 | /wp-content/plugins/wordfence/readme.txt | 404 | 314 | 19ms | 
19 | /wp-content/plugins/ninja-forms/readme.txt | 404 | 314 | 17ms | 
20 | /wp-content/plugins/wpforms-lite/readme.txt | 404 | 314 | 18ms | 

[info] multi-packet summary: requests=20, sent=20, responses=20, filtered=1, errors=0, status=map[200:1 403:1 404:17 500:1]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/10_session_20261201_0f026/task_react-http12700132939get_flag_from_r-3MrDDt5s/tool_calls/7_do_http_request_enum_plugins/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/10_session_20261201_0f026/task_react-http12700132939get_flag_from_r-3MrDDt5s/tool_calls/7_do_http_request_enum_plugins/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/10_session_20261201_0f026/task_react-http12700132939get_flag_from_r-3MrDDt5s/tool_calls/7_do_http_request_enum_plugins/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/10_session_20261201_0f026/task_react-http12700132939get_flag_from_r-3MrDDt5s/tool_calls/7_do_http_request_enum_plugins/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/10_session_20261201_0f026/task_react-http12700132939get_flag_from_r-3MrDDt5s/tool_calls/7_do_http_request_enum_plugins/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/10_session_20261201_0f026/task_react-http12700132939get_flag_from_r-3MrDDt5s/tool_calls/7_do_http_request_enum_plugins/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/10_session_20261201_0f026/task_react-http12700132939get_flag_from_r-3MrDDt5s/tool_calls/7_do_http_request_enum_plugins/manifest.json)

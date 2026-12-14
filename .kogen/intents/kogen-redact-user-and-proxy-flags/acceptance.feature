Feature: Redact user and proxy credentials in command summaries

  Scenario: Keep command text while hiding user and proxy passwords
    Then kogen-redact-user-and-proxy-flags: Bash tool argument summaries contain exactly the following commands
      | input                                        | summary                                        |
      | curl -uuser:pass                             | curl -uuser:[redacted]                         |
      | curl -uuser:s3cr3t                           | curl -uuser:[redacted]                         |
      | curl -u'user:two words'                      | curl -u'user:[redacted]'                       |
      | curl -u"user:two words"                      | curl -u"user:[redacted]"                       |
      | curl '-uuser:two words'                      | curl '-uuser:[redacted]'                       |
      | curl --user=user:pass                        | curl --user=user:[redacted]                    |
      | curl --user=user:s3cr3t                      | curl --user=user:[redacted]                    |
      | curl --user='user:two words'                 | curl --user='user:[redacted]'                  |
      | curl --user="user:two words"                 | curl --user="user:[redacted]"                  |
      | curl "--user=user:two words"                 | curl "--user=user:[redacted]"                  |
      | curl -U user:s3cr3t                          | curl -U user:[redacted]                        |
      | curl -U 'user:two words'                     | curl -U 'user:[redacted]'                      |
      | curl -U "user:two words"                     | curl -U "user:[redacted]"                      |
      | curl -Uuser:pass:tail                        | curl -Uuser:[redacted]                         |
      | curl -U'user:two words'                      | curl -U'user:[redacted]'                       |
      | curl -U"user:two words"                      | curl -U"user:[redacted]"                       |
      | curl '-Uuser:two words'                      | curl '-Uuser:[redacted]'                       |
      | curl -U=user:s3cr3t                          | curl -U=user:[redacted]                        |
      | curl -U='user:two words'                     | curl -U='user:[redacted]'                      |
      | curl -U="user:two words"                     | curl -U="user:[redacted]"                      |
      | curl --proxy-user user:s3cr3t                | curl --proxy-user user:[redacted]              |
      | curl --proxy-user 'user:two words'           | curl --proxy-user 'user:[redacted]'            |
      | curl --proxy-user "user:two words"           | curl --proxy-user "user:[redacted]"            |
      | curl --proxy-useruser:s3cr3t                 | curl --proxy-useruser:[redacted]               |
      | curl --proxy-user'user:two words'            | curl --proxy-user'user:[redacted]'             |
      | curl --proxy-user"user:two words"            | curl --proxy-user"user:[redacted]"             |
      | curl '--proxy-useruser:two words'            | curl '--proxy-useruser:[redacted]'             |
      | curl --proxy-user=user:s3cr3t                | curl --proxy-user=user:[redacted]              |
      | curl --proxy-user='user:two words'           | curl --proxy-user='user:[redacted]'            |
      | curl --proxy-user="user:two words"           | curl --proxy-user="user:[redacted]"            |
      | curl "--proxy-user=user:two words"           | curl "--proxy-user=user:[redacted]"            |
      | curl -u user:pass                            | curl -u user:[redacted]                        |
      | curl -u user:s3cr3t                          | curl -u user:[redacted]                        |
      | curl --user 'user:two words'                 | curl --user 'user:[redacted]'                  |
      | curl https://user:s3cr3t@example.test/file   | curl https://user:[redacted]@example.test/file |
      | curl -H 'Authorization: Bearer fake-token'   | curl -H 'Authorization: [redacted]'            |
      | curl --user-agent='client:version' --verbose | curl --user-agent='client:version' --verbose   |

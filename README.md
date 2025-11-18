# Unz!

[![builds.sr.ht status](https://builds.sr.ht/~birkedal/unz/commits/main/basic.yml.svg)](https://builds.sr.ht/~birkedal/unz/commits/main/basic.yml?)

## Unpack things!
```bash
# Simple and easy
unz archive.tar.gz2

# Because why not
unz weird_archive.tar.gz.Z.gzip2

# No `wget` followed by tar arguments and no .tar.gz artifact laying around
unz https://cdn.kernel.org/pub/linux/kernel/v4.x/linux-4.0.1.tar.gz

# "I went ahead and put it in our S3 bucket"
unz s3://mylovelycoworker/files4friends/company_secrets.tar.bz2
```

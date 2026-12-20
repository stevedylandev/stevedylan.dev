---
title: "A Simple File Server"
publishDate: "2026-12-05T13:07:34Z"
description: "How to setup a temporary file sharing server using SSH and Caddy"
tags: ["developer tools", "programming", "linux"]
ogImage: "/blog-images/pigeon.png"
hidden: false
---

![hero image](/blog-images/pigeon.png)

I'm part of a IRC server where we often use multiple different services to share images or files since there is no native support for that in IRC. The challenge is uptime. Due to being publicly available services they often come under attack or they start to host content they shouldn't be. Yesterday it was so bad that almost all popular options were down, so I thought "how hard could it be?" Turns out it's dead simple. I spun one up in about 30 mins, and all you need is a VPS, a domain, SSH, and Caddy. In this guide I'll show you how to set one up yourself in a way that keeps access gated to your community members as well as keeps files temporary. This guide assumes you have some basic knowledge around Linux server and SSH.

## Initial VPS Setup

First thing you'll need is a VPS. Size can be pretty minimal if you plan to keep the access tight, I put mine on a dinky 512Mb ram and 1 CPU core setup. I would advise running all these commands as **`root`** for simplicity. Once the VPS is setup you can point a domain to the VPS IP address. This would be a `A` record for your domain DNS. You can use a custom subdomain or use the root.

|Type|Name|Value|TTL|
|---|---|---|---|
|A|@|203.0.113.10|3600|

Next we need to create a user that will act as the account your members sign into. For mine I used "up", so a connection works like `sftp up@renaissance.computer`. 

```bash
adduser up
```

You can use any password you want, we'll be locking it down to SSH key only access soon. We'll also want to configure the firewall if you have `ufw` installed. 

```bash
ufw allow OpenSSH
ufw allow 80,443/tcp
ufw enable
```

## The Jail

An interesting challenge with giving members SSH access to a user is that technically they could access a lot more than just the files they upload. To prevent any cheeky behavior, we're going to create a chroot jail. This is a directory that the user will SSH into that will prevent them from leaving and exploring the rest of the VPS. To do this we'll create a few directories with specific permissions to our user and root.

```bash
mkdir -p /srv/jail/uploads
chown root:root /srv/jail && chmod 755 /srv/jail
chown up:up /srv/jail/uploads
```

We'll come back to this directory later when we update the SSH config.

## Keys

In order for your members to use the upload server, they will need to have their SSH public keys added to the `authorized_keys` file. This is something you as the admin will have to do, but there are probably other ways to automate this like a symlink to a git repo. We'll be storing ours under the `/etc/ssh/` directory.

```bash
mkdir -p /etc/ssh/authorized_keys
touch /etc/ssh/authorized_keys/up
chown -R root:root /etc/ssh/authorized_keys
chmod 755 /etc/ssh/authorized_keys && chmod 644 /etc/ssh/authorized_keys/up
```

The permissions we've set make sure that only the `root` user can alter the file. After we've completed the setup you can add your member's SSH keys by editing `/etc/ssh/authorized_keys/up`.

## SSH Config

The `sshd_config` is where the majority of our key changes will be. Start by editing `/etc/ssh/sshd_config` as `root`. Near the top of the file we'll point to our new `authorized_keys` file.

```
AuthorizedKeysFile /etc/ssh/authorized_keys/%u .ssh/authorized_keys
```

Now at the bottom of the file we're going to have some special rules for the `up` user.

```
Match User up
    DisableForwarding yes
    PermitTTY no
    PasswordAuthentication no
    ChrootDirectory /srv/jail
    ForceCommand internal-sftp -d /uploads -u 022
```

This is going to land the user directly into our chroot jail (`/uploads` specifically) and make sure they can only use `sftp`. That way they can upload files and not touch anything else in the server. Go ahead and run the following commands for the changes to take effect.

```bash
sshd -t && systemctl reload ssh
```

After changes like these its good to keep your existing connection open then try ssh'ing into the machine again in a separate window to make sure everything works.

## Web Server with Caddy

We've got everything we need now for users to upload their files, and now we need to make sure our server can deliver them over HTTPS. To do this we'll use Caddy, and you won't believe how easy this is. First install Caddy:

```bash
apt install -y caddy
```

Next update the Caddyfile in `/etc/caddy/Caddyfile`

```
renaissance.computer {
    root * /srv/jail/uploads
    file_server
    header Cache-Control "public, max-age=28800"
}
```

These rules basically mean any http request to the root path will serve the path in `/srv/jail/uploads` where our users will put their files. You can tweak this to do specific paths if you'd like, and make sure the domain matches what you set up on your DNS record. I've personally tweaked mine a bit to serve a homepage as well as the file paths. Now we can validate the config is correct and reload caddy.

```bash
caddy validate --config /etc/caddy/Caddyfile && systemctl reload caddy
```

The beauty of Caddy is that it will automatically handle your Let's Encrypt SSL certificates as well as all our server requests in just one program. All it took was an install, a few lines of configuration, and we're done.

## Expiration Policy

To help prevent the server from filling up with old files that nobody really needs, we can set a `tmpfile` policy that will clean up files older than 8 hours. We'll do this by creating a config file with our rules:

```bash
echo 'e /srv/jail/uploads - - - mM:8h' | tee /etc/tmpfiles.d/uploads.conf
```

The `mM` targets files and directories by modification time, so accessing a file through the web server won't refresh a file's expiration. In order for this rule to run more frequently we'll need to update the tmpfile sweep cadence. Create the directory and file:

```bash
mkdir -p /etc/systemd/system/systemd-tmpfiles-clean.timer.d
touch /etc/systemd/system/systemd-tmpfiles-clean.timer.d/override.conf
```

Then add the following configuration to `override.conf`:

```ini
[Timer]
OnUnitActiveSec=15min
```

This will run the sweep every 15mins, cleaning files that are older than 8 hours. Then we can reload our tmpfile timer:

```bash
systemctl daemon-reload
systemctl restart systemd-tmpfiles-clean.timer
```


## Using the Server

All of our setup is complete, the last thing to do is actually try it out. First make sure your SSH public key is in `/etc/ssh/authorized_keys/up`, then try a file upload:

```bash
scp file.png up@renaissance.computer:
```

The file will be accessible by the exact name: `https://renaissance.computer/file.png` You can also use a classic interactive shell with the `sftp` command. 

```bash
sftp up@renaissance.computer
```

|Server|Local Machine|Description|
|---|---|---|
|ls|lls|List files|
|pwd|lpwd|Print working directory|
|cd|lcd|Change directory|

Uploading or downloading can be done with `put` and `get`

```
sftp> put file.png        # your machine → server
sftp> get file.png        # server → your machine
```

Another fun one is using `sshfs` where you can mount the connection to your file system.

```bash
mkdir -p ~/mnt/renaissance
sshfs up@renaissance.computer:/uploads ~/mnt/renaissance
ls ~/mnt/renaissance
fusermount3 -u ~/mnt/renaissance
```

## Wrapping Up

This was such a fun exercise to demonstrate that sometimes the simplest solution to a problem doesn't require building a whole new solution or setting up some massive self hosted app. With a few tweaks we could also make this a self hosted git instance. Hope you enjoyed it and find ways to explore simple solutions yourself! 

<details>
<summary>smol bonus</summary>

for the emacs users thanks to [cashmere](https://cashmere.rs)

```elisp
;;; commands.el --- commands  -*- lexical-binding: t -*-

;;;###autoload
(defun cashmere/irc-upload-recent-screenshot ()
  "upload recent screenshot to renaissance.computer"
  (interactive)
  (let* ((file-path
          (car (last (directory-files "~/Pictures/Screenshots/" 't "\\.png\\'"))))
         (file-name
          (file-name-nondirectory file-path))
         (url (concat "https://renaissance.computer/" file-name)))
    (make-process
     :name "upload-file"
     :command
     (list "scp" file-path "up@renaissance.computer:")
     :sentinel
     (lambda (process _event)
       (unless (process-live-p process)
         (kill-new url)
         (message "%s yanked to clipboard" url))))))
```
</details>

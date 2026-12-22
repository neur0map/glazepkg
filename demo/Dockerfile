# A machine with real packages from several managers, for recording the demos.
FROM archlinux:latest
RUN pacman -Syu --noconfirm --needed base-devel git npm python-pipx uv go \
      ripgrep fd bat fzf neovim htop jq tmux eza zoxide git-delta \
 && useradd -m demo && echo 'demo ALL=(ALL) NOPASSWD: ALL' > /etc/sudoers.d/demo
USER demo
WORKDIR /home/demo
ENV LANG=C.UTF-8 COLORTERM=truecolor TERM=xterm-256color
ENV PATH=/home/demo/.npm/bin:/home/demo/.local/bin:/home/demo/go/bin:/usr/local/bin:/usr/bin
RUN git clone -q --depth 1 https://aur.archlinux.org/yay-bin.git /tmp/yay \
 && (cd /tmp/yay && makepkg -si --noconfirm) && rm -rf /tmp/yay
RUN npm config set prefix ~/.npm \
 && npm install -g typescript@5.6.2 prettier@3.3.0 serve \
 && pipx install black==24.8.0 && pipx install httpie \
 && uv tool install ruff@0.6.9 && uv tool install yt-dlp \
 && go install golang.org/x/tools/cmd/goimports@v0.25.0
RUN echo 'PS1="\[\e[1;35m\]❯\[\e[0m\] "' > ~/.bashrc
COPY gpk /usr/local/bin/gpk

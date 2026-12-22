Output demo/install.gif
Source demo/common.tape
Hide
Type "clear; docker run --rm -it gpk-demo bash"
Enter
Sleep 2s
Type "mkdir -p ~/.config/glazepkg; printf '[search]\nbottom_up = true\n' > ~/.config/glazepkg/config.toml; gpk list >/dev/null 2>&1; clear"
Enter
Sleep 9s
Show
Type "gpk bottom"
Enter
Sleep 4s
Type "1"
Sleep 600ms
Enter
Sleep 2.5s
Type "y"
Enter
Sleep 2s
Enter
Sleep 4s

# Offline Arch Wiki

Offline arch wiki is a tool to search a local arch wiki.

## Description

Offline arch wiki uses a dmenu to provide the user with the html files.
xdg-open is used to open a browser that then serves you the file as a page.

## Getting Started

### Dependencies

* golang
* make
* locally installed arch wiki
* A dmenu program with stdin mode

### Installing

* You will need to clone the repository.
* Go into the cloned repository and use the command ``make`` or ``make install``.
* If you're missing the local arch wiki, you can install it on arch with ``sudo pacman -Sy arch-wiki-docs``
* You can use these command for example.
```
~ git clone https://github.com/KirppuAapo/offline-arch-wiki.git
~ cd offline-arch-wiki
~ make install
```

### Executing program

* If you used ``make install``, the program the program is in your $PATH and can be simply called with ``offline-arch-wiki``
* Otherwise you can use ``./offline-arch-wiki`` which will refer to the binary built in the repository.


## Help

The ``make`` will fail if you don't have the command in the CMD variable of the Makefile.
By default it will use "wofi -d -i", so if you do not have this program installed, either you install wofi or you set the CMD variable manually to be some dmenu you have, for example, if you're on x11 you could have rofi installed and you would then ``make CMD="rofi -dmenu"``.
The same goes for AWP, because ``make`` will fail if AWP is not a directory.
```
~ make CMD="dmenu -i" AWP="/path/to/arch-wiki/html/en"
```
If your program compiled and it doesn't work, you can use the -l flag to enable logging.
```
~ offline-arch-wiki -l
```

## Authors

Contributors names and contact info

ex. Dominique Pizzie  
ex. [@DomPizzie](https://twitter.com/dompizzie)

## License

This project is licensed under the [NAME HERE] License - see the LICENSE.md file for details
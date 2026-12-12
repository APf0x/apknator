# APKnator

## Usage

to initialize the cli you first to move it in any directory that is in $PATH i use `/usr/local/bin/ap`

so just run `sudo mv [name of the exe] /usr/local/bin/ap` and `chmod +x /usr/local/bin/ap`

now you download all the needed dependencies with `ap download`, they will be stored in ~/.cache/android-apk in case you want to delete them later on

- if you know how android development works then you dont really need this step, but it is recommended because of the current limits of the builder

go anywhere and type `ap template` it will create a folder named my-app you can either open it`cd my-app` or just run `ap build` its the same right now if you build twice in different places it is going to create a little bit of a mess, so it is reccomended to `cd` in the folder

the template is just the test to see whether everything is working as intended

for the last step you need to turn developer mode on on your device, to do that go to your most trusty ai and ask him "how do i turn on developer mode on [your phone model]", lastly allow usb debugging, or app downloading depending on your device and type in the console `adb get-state` if you dont have adb go get it, tho it usually comes preinstalled

lastly just type in your working directory `adb install dist/unsigned_base-aligned-debugSigned.apk` and it should aks you for an authorization, just say yes, and you shoul have a helloworld program on your phone

## tldr?

### Installation

```
sudo mv ap /usr/local/bin/ap
sudo chmod +x /usr/local/bin/ap
ap download
```

### First Project
```
ap template
cd my-app
ap build
adb install dist/unsigned_base-aligned-debugSigned.apk
```

# why

> "Don't be evil" — Google

Google's motto was originally "Don't be evil," but in 2018 they decided to remove it. Before doing so, they had expanded it to: "And remember... don't be evil, and if you see something that you think isn't right – speak up!" The irony of this is deeply felt.

For years, Android developers have had to put up with Google's invasive telemetry and absurd user agreements that essentially require selling your soul just to use their Android developer IDE. Today that ends with **apknator**, I called it that because it sounds cool. The tool's main purpose is to compile and build `.apk` files and sign them.

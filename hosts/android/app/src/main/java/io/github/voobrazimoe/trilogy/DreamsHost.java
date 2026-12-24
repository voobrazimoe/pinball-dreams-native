package io.github.voobrazimoe.trilogy;

public class DreamsHost extends HostActivity {
    @Override Game game() { return new DreamsGame(); }
    @Override GameData data() { return new DreamsData(this); }
}

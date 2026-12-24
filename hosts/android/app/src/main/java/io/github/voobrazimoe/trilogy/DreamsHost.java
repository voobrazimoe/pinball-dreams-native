package io.github.voobrazimoe.trilogy;

import java.util.List;

public class DreamsHost extends HostActivity {
    @Override Game game() { return new DreamsGame(); }
    @Override GameData data() {
        return new PickedData(this,new PickedGame.Names(List.of("pd.exe","pd2.exe"),
                List.of("deluxe","dreams1","dreams2","history","music","intro"),"dream"),
                "No Pinball Dreams found there. Select the GOG installer, or the folder with PD.EXE or PD2.EXE.");
    }
}

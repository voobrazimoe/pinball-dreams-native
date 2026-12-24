package io.github.voobrazimoe.trilogy;

import java.util.Arrays;

public final class DreamsGameTest {
    static void check(boolean value) { if (!value) throw new AssertionError(); }
    public static void main(String[] args) {
        DreamsGame game=new DreamsGame();
        SemanticUi ui=new SemanticUi(game);
        ui.update(SemanticUi.SELECTOR,4,4);
        check(Arrays.equals(ui.actions(),new String[]{"Neptune","Safari","Revenge","Stall Turn","Settings"}));
        check(ui.code("Neptune")==59 && ui.code("Stall Turn")==62 && ui.code("Settings")==68);
        // The Deluxe menu has a pointer, so no cards.
        ui.update(SemanticUi.SELECTOR,0,4|128);
        check(ui.pointer() && ui.actions().length==0);
        // Side colors stay dark and muted.
        for (int t=0;t<8;t++) {
            int c=game.sideColour(t), high=0, low=255;
            for (int shift=0;shift<24;shift+=8) { high=Math.max(high,c>>shift&255); low=Math.min(low,c>>shift&255); }
            check(high>=0x50 && high<0x68 && high-low<0x30);
        }
        System.out.println("PASS: the Dreams selector and side colors");
    }
}

package io.github.voobrazimoe.trilogy;

/** The engine numbers the eight tables 0 to 7; a DOS edition has four of them. */
final class DreamsGame extends Game {
    static final String[] TABLES={"Ignition","Steel Wheel","Beat Box","Nightmare",
            "Neptune","Safari","Revenge","Stall Turn"};
    private static final int[] SIDES={
            0xff562c30, // Ignition: rocket red
            0xff54402f, // Steel Wheel: copper
            0xff443056, // Beat Box: stage violet
            0xff2c4650, // Nightmare: cold slate
            0xff2c3a56, // Neptune: deep blue
            0xff54482c, // Safari: savanna
            0xff3c5046, // Revenge: robot green
            0xff344a58, // Stall Turn: sky
    };
    private static boolean known(int table) { return table>=0 && table<TABLES.length; }
    @Override String[] title() { return new String[]{"Pinball","Dreams"}; }
    @Override String logTag() { return "PinballDreams"; }
    @Override String tableName(int table) { return known(table) ? TABLES[table] : null; }
    @Override int sideColour(int table) { return known(table) ? SIDES[table] : 0xff000000; }
    /** The DOS selector of the edition that table belongs to; Deluxe has a pointer menu instead. */
    @Override String[] cards(int table) {
        int first=known(table) ? table/4*4 : 0;
        return new String[]{TABLES[first],TABLES[first+1],TABLES[first+2],TABLES[first+3],"Settings"};
    }
    @Override int cardCode(int index) { return index==4 ? 68 : 59+index; } // F10
    @Override String cardHint(int index) { return index==4 ? "F10" : "F"+(index+1); }
    @Override String importHelp() {
        return "Select the GOG installer, or the folder with your original game: Pinball Dreams or Pinball Dreams 2 for DOS, or an installed GOG copy.";
    }
    @Override String secondAction() { return "Import GOG installer"; }
    @Override String secondBusy() { return "Importing…"; }
}

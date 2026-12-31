package com.jamalxcode.ledcap;

import android.app.Activity;
import android.text.Editable;
import android.text.TextWatcher;
import android.view.View;
import android.view.ViewGroup;
import android.widget.ArrayAdapter;
import android.widget.CheckedTextView;
import android.widget.EditText;
import android.widget.ListView;

import androidx.appcompat.app.AlertDialog;

import com.google.android.material.dialog.MaterialAlertDialogBuilder;
import com.jamalxcode.ledcap.core.ledcap.Drawings;
import com.jamalxcode.ledcap.core.ledcap.Ledcap;

import java.util.ArrayList;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Locale;
import java.util.Set;
import java.util.function.Consumer;

/** A searchable list of everything that can go on the cap: messages, drawings and party shows. */
final class Picker {
    static void show(Activity a, Hub hub, String title, boolean many, Consumer<List<String>> done) {
        List<String> all = new ArrayList<>();
        for (Message m : hub.messages()) all.add("msg:" + m.json());
        Drawings d = hub.drawings();
        for (int i = 0; i < d.size(); i++) all.add("art:" + d.name(i));
        Set<String> fav = hub.favourites();
        for (String id : fav) if (Ledcap.partyIndex(id) >= 0) all.add("party:" + id);
        for (int i = 0; i < Ledcap.partyCount(); i++) if (!fav.contains(Ledcap.partyID(i))) all.add("party:" + Ledcap.partyID(i));

        View v = a.getLayoutInflater().inflate(R.layout.picker, null);
        ListView list = v.findViewById(R.id.picker_list);
        Set<String> picked = new LinkedHashSet<>();
        int row = many ? android.R.layout.simple_list_item_multiple_choice : android.R.layout.simple_list_item_1;
        List<String> shown = new ArrayList<>(all);
        ArrayAdapter<String> ad = new ArrayAdapter<String>(a, row, shown) {
            @Override public View getView(int i, View old, ViewGroup p) {
                android.widget.TextView t = (android.widget.TextView) super.getView(i, old, p);
                t.setText(hub.title(shown.get(i)));
                if (t instanceof CheckedTextView) ((CheckedTextView) t).setChecked(picked.contains(shown.get(i)));
                return t;
            }
        };
        list.setAdapter(ad);
        MaterialAlertDialogBuilder b = new MaterialAlertDialogBuilder(a).setTitle(title).setView(v).setNegativeButton("Cancel", null);
        if (many) b.setPositiveButton("Add", (x, w) -> done.accept(new ArrayList<>(picked)));
        AlertDialog dlg = b.show();
        list.setOnItemClickListener((p, view, i, id) -> {
            String ref = shown.get(i);
            if (!many) {
                dlg.dismiss();
                done.accept(List.of(ref));
                return;
            }
            if (!picked.remove(ref)) picked.add(ref);
            dlg.getButton(AlertDialog.BUTTON_POSITIVE).setText(picked.isEmpty() ? "Add" : "Add " + picked.size());
            ad.notifyDataSetChanged();
        });
        v.<EditText>findViewById(R.id.picker_search).addTextChangedListener(new TextWatcher() {
            public void beforeTextChanged(CharSequence s, int x, int c, int y) { }
            public void onTextChanged(CharSequence s, int x, int c, int y) { }
            public void afterTextChanged(Editable s) {
                String q = s.toString().trim().toLowerCase(Locale.ROOT);
                shown.clear();
                for (String r : all) if (hub.title(r).toLowerCase(Locale.ROOT).contains(q)) shown.add(r);
                ad.notifyDataSetChanged();
            }
        });
    }

    private Picker() { }
}

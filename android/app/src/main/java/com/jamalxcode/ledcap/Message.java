package com.jamalxcode.ledcap;

import com.jamalxcode.ledcap.core.ledcap.Image;

import org.json.JSONArray;
import org.json.JSONException;
import org.json.JSONObject;

import java.util.ArrayList;
import java.util.List;

/** A message and how it looks. The JSON is the same as the Mac app's (message/message.go). */
final class Message {
    String text = "", color = "white", effect = "left";
    List<String> words = new ArrayList<>(); // colour per word, "" = color
    boolean thin;

    /** Reads a saved entry: an object, or just the text from versions before 1.8. */
    static Message parse(Object o) {
        Message m = new Message();
        if (o instanceof String && ((String) o).startsWith("{")) {
            try { o = new JSONObject((String) o); } catch (JSONException ignored) { }
        }
        if (o instanceof JSONObject && !((JSONObject) o).optString("text").isEmpty()) {
            JSONObject j = (JSONObject) o;
            m.text = j.optString("text");
            m.color = j.optString("color", "white");
            m.effect = j.optString("effect", "left");
            m.thin = j.optBoolean("thin");
            JSONArray w = j.optJSONArray("words");
            for (int i = 0; w != null && i < w.length(); i++) m.words.add(w.optString(i));
        } else {
            m.text = String.valueOf(o);
        }
        return m;
    }

    JSONObject json() {
        try {
            JSONObject j = new JSONObject().put("text", text).put("color", color).put("effect", effect);
            if (words.stream().anyMatch(w -> !w.isEmpty())) j.put("words", new JSONArray(words));
            if (thin) j.put("thin", true);
            return j;
        } catch (JSONException e) {
            throw new IllegalStateException(e);
        }
    }

    Image render(int h, int w) throws Exception { return TextRenderer.render(text, color, words, !thin, h, w); }
}

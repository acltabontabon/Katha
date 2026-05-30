package com.katha.app;

import com.katha.domain.Katha;
import com.katha.domain.RangeFormatting;
import com.katha.dto.ChapterRangePayloadDTO;
import com.katha.dto.KathaDTO;

/** Converts the {@link Katha} aggregate into the wire {@link KathaDTO} the React UI consumes. */
public final class DtoMapper {

    private DtoMapper() {
    }

    public static KathaDTO toKathaDTO(Katha k) {
        var pres = RangeFormatting.present(k.range());
        var range = new ChapterRangePayloadDTO(pres.start(), pres.end(), pres.label(), k.range().preset());
        return new KathaDTO(
                k.id(),
                k.createdAt() == null ? "" : k.createdAt().toString(),
                range,
                k.source(),
                k.chapter(),
                k.material(),
                k.generation(),
                k.sourceMetadata());
    }
}

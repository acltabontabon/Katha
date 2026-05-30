package com.katha.storage;

import com.katha.domain.Katha;
import com.katha.domain.SourceActivityCounts;
import com.katha.dto.ChapterSummaryDTO;
import java.util.List;
import java.util.Optional;

/** Persistence for generated chapters. */
public interface ChapterRepository {

    /** Persists a chapter, assigning a UUID id when blank. Returns the stored id. */
    String save(Katha katha, SourceActivityCounts counts);

    Optional<Katha> get(String id);

    List<ChapterSummaryDTO> listRecent(int limit);

    void delete(String id);

    void deleteAll();

    boolean hasAnyChapters();

    /** Filesystem path of the SQLite database (for the local-data-path UI). */
    String databasePath();
}

package com.katha.app;

import com.katha.dto.ChapterSummaryDTO;
import com.katha.dto.KathaDTO;
import com.katha.storage.ChapterRepository;
import java.util.List;
import java.util.Optional;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.stereotype.Service;

/** Read/manage saved chapters (backs the recent-list, reader, and archive UI). */
@Service
public class ChapterService {

    private final ChapterRepository repository;
    private final String appVersion;

    public ChapterService(ChapterRepository repository, @Value("${katha.version:0.3.0}") String appVersion) {
        this.repository = repository;
        this.appVersion = appVersion;
    }

    public List<ChapterSummaryDTO> recentChapters(int limit) {
        return repository.listRecent(limit);
    }

    public Optional<KathaDTO> getChapter(String id) {
        return repository.get(id).map(DtoMapper::toKathaDTO);
    }

    public void deleteChapter(String id) {
        repository.delete(id);
    }

    public void deleteAllChapters() {
        repository.deleteAll();
    }

    public String appVersion() {
        return appVersion;
    }

    public String localDataPath() {
        return repository.databasePath();
    }
}

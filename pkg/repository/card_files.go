package repository

import (
	"context"

	"dragonforge/gen/api/card"
	"dragonforge/gen/api/file"
)

type FileStorage interface {
	Save(ctx context.Context, file *file.FileUpload) (string, error)
	Delete(ctx context.Context, url string) error
}

func (r *cardRepository) prepareGallery(
	ctx context.Context,
	req *card.UpdateRequest,
	current []string,
	uploaded *[]string,
) (update bool, final []string, err error) {
	hasNewFiles := req.Gallery != nil && len(req.GetGallery()) > 0
	hasExplicitURLs := req.GalleryUrls != nil

	if !hasNewFiles && !hasExplicitURLs {
		return false, current, nil
	}

	var newUrls []string
	if hasNewFiles {
		newUrls, err = r.saveFiles(ctx, req.GetGallery())
		if err != nil {
			return false, nil, Wrap(err, "save gallery")
		}
		*uploaded = newUrls
	}

	var base []string
	if hasExplicitURLs {
		base = req.GetGalleryUrls()
	} else {
		base = current
	}

	final = make([]string, 0, len(base)+len(newUrls))
	final = append(final, base...)
	final = append(final, newUrls...)

	return true, final, nil
}

func (r *cardRepository) saveFile(ctx context.Context, f *file.FileUpload) (string, error) {
	if f == nil || len(f.GetContent()) == 0 {
		return "", nil
	}
	if r.storage == nil {
		return "", ErrFileStorageNotConfigured
	}
	return r.storage.Save(ctx, f)
}

func (r *cardRepository) saveFiles(ctx context.Context, files []*file.FileUpload) ([]string, error) {
	if len(files) == 0 {
		return nil, nil
	}
	if r.storage == nil {
		return nil, ErrFileStorageNotConfigured
	}
	out := make([]string, 0, len(files))
	for _, f := range files {
		if f == nil || len(f.GetContent()) == 0 {
			continue
		}
		url, err := r.storage.Save(ctx, f)
		if err != nil {
			for _, u := range out {
				if derr := r.storage.Delete(ctx, u); derr != nil {
					r.log.Warn("card: rollback file", "url", u, "error", derr)
				}
			}
			return nil, err
		}
		out = append(out, url)
	}
	return out, nil
}

func (r *cardRepository) deleteFile(ctx context.Context, url string) error {
	if url == "" || r.storage == nil {
		return nil
	}
	return r.storage.Delete(ctx, url)
}

func (r *cardRepository) cleanupFiles(ctx context.Context, label string, gallery []string) {
	if label != "" {
		if err := r.deleteFile(ctx, label); err != nil {
			r.log.Warn("card: cleanup label", "url", label, "error", err)
		}
	}
	for _, u := range gallery {
		if u == "" {
			continue
		}
		if err := r.deleteFile(ctx, u); err != nil {
			r.log.Warn("card: cleanup gallery", "url", u, "error", err)
		}
	}
}

package engine

import (
	"image"

	"github.com/metatube-community/metatube-sdk-go/common/number"
	R "github.com/metatube-community/metatube-sdk-go/constant"
	"github.com/metatube-community/metatube-sdk-go/detector"
	"github.com/metatube-community/metatube-sdk-go/engine/providerid"
	"github.com/metatube-community/metatube-sdk-go/imageutil"
	"github.com/metatube-community/metatube-sdk-go/model"
	mt "github.com/metatube-community/metatube-sdk-go/provider"
	"github.com/metatube-community/metatube-sdk-go/provider/fc2/fc2util"
)

// Default position constants for different kind of images.
const (
	defaultActorPrimaryImagePosition  = 0.5
	defaultMoviePrimaryImagePosition  = 1.0
	defaultMovieThumbImagePosition    = 0.5
	defaultMovieBackdropImagePosition = 0.0
)

func (e *Engine) GetActorPrimaryImage(pid providerid.ProviderID) (image.Image, error) {
	info, err := e.GetActorInfoByProviderID(pid, true)
	if err != nil {
		return nil, err
	}
	if len(info.Images) == 0 {
		return nil, mt.ErrImageNotFound
	}
	return e.GetImageByURL(
		e.MustGetActorProviderByName(pid.Provider), info.Images[0],
		R.PrimaryImageRatio, defaultActorPrimaryImagePosition, false,
	)
}

func (e *Engine) GetMoviePrimaryImage(pid providerid.ProviderID, ratio, pos float64) (image.Image, error) {
	url, info, err := e.getPreferredMovieImageURLAndInfo(pid, true)
	if err != nil {
		return e.getFC2FallbackMovieImage(pid, "", true, ratio, pos, R.PrimaryImageRatio, defaultMoviePrimaryImagePosition, true, err)
	}
	if ratio < 0 /* default primary ratio */ {
		ratio = R.PrimaryImageRatio
	}
	var auto bool
	if pos < 0 /* manual position disabled */ {
		pos = defaultMoviePrimaryImagePosition
		auto = number.RequiresFaceDetection(info.Number)
	}
	img, err := e.GetImageByURL(
		e.MustGetMovieProviderByName(pid.Provider),
		url, ratio, pos, auto,
	)
	if err != nil {
		return e.getFC2FallbackMovieImage(pid, url, true, ratio, pos, ratio, pos, auto, err)
	}
	return img, nil
}

func (e *Engine) GetMovieThumbImage(pid providerid.ProviderID) (image.Image, error) {
	url, _, err := e.getPreferredMovieImageURLAndInfo(pid, false)
	if err != nil {
		return e.getFC2FallbackMovieImage(pid, "", false, R.ThumbImageRatio, defaultMovieThumbImagePosition, R.ThumbImageRatio, defaultMovieThumbImagePosition, false, err)
	}
	img, err := e.GetImageByURL(
		e.MustGetMovieProviderByName(pid.Provider), url,
		R.ThumbImageRatio, defaultMovieThumbImagePosition, false,
	)
	if err != nil {
		return e.getFC2FallbackMovieImage(pid, url, false, R.ThumbImageRatio, defaultMovieThumbImagePosition, R.ThumbImageRatio, defaultMovieThumbImagePosition, false, err)
	}
	return img, nil
}

func (e *Engine) GetMovieBackdropImage(pid providerid.ProviderID) (image.Image, error) {
	url, _, err := e.getPreferredMovieImageURLAndInfo(pid, false)
	if err != nil {
		return e.getFC2FallbackMovieImage(pid, "", false, R.BackdropImageRatio, defaultMovieBackdropImagePosition, R.BackdropImageRatio, defaultMovieBackdropImagePosition, false, err)
	}
	img, err := e.GetImageByURL(
		e.MustGetMovieProviderByName(pid.Provider), url,
		R.BackdropImageRatio, defaultMovieBackdropImagePosition, false,
	)
	if err != nil {
		return e.getFC2FallbackMovieImage(pid, url, false, R.BackdropImageRatio, defaultMovieBackdropImagePosition, R.BackdropImageRatio, defaultMovieBackdropImagePosition, false, err)
	}
	return img, nil
}

func (e *Engine) getFC2FallbackMovieImage(
	pid providerid.ProviderID,
	failedURL string,
	thumb bool,
	origRatio, origPos, resolvedRatio, resolvedPos float64,
	auto bool,
	origErr error,
) (image.Image, error) {
	switch pid.Provider {
	case "FC2", "FC2DB", "FC2PPVDB", "fc2hub", "JavDB":
	default:
		return nil, origErr
	}
	fc2ID := fc2util.ParseNumber(pid.ID)
	if fc2ID == "" {
		return nil, origErr
	}
	for _, altName := range []string{"FC2DB", "FC2", "FC2PPVDB"} {
		if altName == pid.Provider || !e.IsMovieProvider(altName) {
			continue
		}
		altPID := providerid.ProviderID{Provider: altName, ID: fc2ID}
		altURL, altInfo, err := e.getPreferredMovieImageURLAndInfo(altPID, thumb)
		if err != nil || altURL == "" || altURL == failedURL {
			continue
		}
		r, p, a := resolvedRatio, resolvedPos, auto
		if failedURL == "" {
			if origRatio < 0 {
				r = resolvedRatio
			} else {
				r = origRatio
			}
			if origPos < 0 {
				p = resolvedPos
				a = a && number.RequiresFaceDetection(altInfo.Number)
			} else {
				p = origPos
				a = false
			}
		}
		if img, err := e.GetImageByURL(e.MustGetMovieProviderByName(altName), altURL, r, p, a); err == nil {
			return img, nil
		}
	}
	return nil, origErr
}

func (e *Engine) GetImageByURL(provider mt.Provider, url string, ratio, pos float64, auto bool) (img image.Image, err error) {
	if img, err = e.getImageByURL(provider, url); err != nil {
		return
	}
	if auto {
		// only turn on advanced for movie providers.
		advancedMode := e.IsMovieProvider(provider.Name())
		axisR, found := detector.FindPrimaryFaceAxisRatio(img, ratio, advancedMode)
		if found {
			pos = axisR // override the default position with detected position.
		}
	}
	return imageutil.CropImagePosition(img, ratio, pos), nil
}

func (e *Engine) getImageByURL(provider mt.Provider, url string) (img image.Image, err error) {
	resp, err := e.Fetch(url, provider)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	img, _, err = imageutil.Decode(resp.Body)
	return
}

func (e *Engine) getPreferredMovieImageURLAndInfo(pid providerid.ProviderID, thumb bool) (url string, info *model.MovieInfo, err error) {
	info, err = e.GetMovieInfoByProviderID(pid, true)
	if err != nil {
		return
	}
	url = info.CoverURL
	if thumb && info.BigThumbURL != "" /* big thumb > cover */ {
		url = info.BigThumbURL
	} else if !thumb && info.BigCoverURL != "" /* big cover > cover */ {
		url = info.BigCoverURL
	}
	return
}

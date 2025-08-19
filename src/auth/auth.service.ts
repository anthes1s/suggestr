import {
  ConflictException,
  Injectable,
  NotFoundException,
  UnauthorizedException,
  UnprocessableEntityException,
} from '@nestjs/common';
import { PrismaService } from 'src/prisma/prisma.service';
import { SignUpDTO } from './dto/sign-up.dto';
import * as argon2 from 'argon2';
import { NodemailerService } from 'src/nodemailer/nodemailer.service';
import { ConfigService } from '@nestjs/config';
import { SignInDTO } from './dto/sign-in.dto';
import { JwtService, TokenExpiredError } from '@nestjs/jwt';
import { Profile } from 'passport-google-oauth20';
import { User } from 'generated/prisma';

@Injectable()
export class AuthService {
  constructor(
    private readonly prisma: PrismaService,
    private readonly mail: NodemailerService,
    private readonly config: ConfigService,
    private readonly jwt: JwtService,
  ) {}

  async googleSignIn(user: User) {
    const accessToken = await this.jwt.signAsync(
      { id: user.id },
      { secret: this.config.get('JWT_SECRET'), expiresIn: '1h' },
    );

    if (!user.refresh_token) {
      const refreshToken = await this.signRefreshToken(user.id);
      return {
        data: {
          user: { id: user.id, email: user.email, name: user.name },
          jwt: {
            accessToken,
            refreshToken,
          },
        },
      };
    }

    try {
      const jwt = await this.jwt.verifyAsync(user.refresh_token, {
        secret: this.config.get('JWT_SECRET'),
      });

      return {
        data: {
          user: { id: user.id, email: user.email, name: user.name },
          jwt: {
            accessToken,
            refreshToken: user.refresh_token,
          },
        },
      };
    } catch (err) {
      if (err instanceof TokenExpiredError) {
        const refreshToken = await this.signRefreshToken(user.id);

        return {
          data: {
            user: { id: user.id, email: user.email, name: user.name },
            jwt: {
              accessToken,
              refreshToken,
            },
          },
        };
      }
    }
  }

  async googleValidation(profile: Profile) {
    const email = profile?.emails?.[0]?.value ?? profile._json?.email;
    const name = `user${profile.id}`;

    if (!email) {
      throw new UnprocessableEntityException(
        `Unable to process user${profile.id} google profile. Email is not set`,
      );
    }

    const user = await this.prisma.user.upsert({
      where: {
        email,
      },
      update: {},
      create: {
        name,
        email,
      },
      select: {
        id: true,
        name: true,
        email: true,
        refresh_token: true,
      },
    });

    return user;
  }

  async signIn(dto: SignInDTO) {
    const user = await this.prisma.user.findUnique({
      where: {
        email: dto.email,
      },
    });

    if (!user) {
      throw new UnauthorizedException('Invalid email and/or password');
    }

    if (!user.password) {
      throw new UnauthorizedException(
        'Users password is not set. Maybe, try to sign in with Google/Apple?',
      );
    }

    const match = await argon2.verify(user.password, dto.password);
    if (!match) {
      throw new UnauthorizedException('Invalid email and/or password');
    }

    const accessToken = await this.jwt.signAsync(
      { id: user.id },
      { secret: this.config.get('JWT_SECRET'), expiresIn: '1h' },
    );

    if (!user.refresh_token) {
      const refreshToken = await this.signRefreshToken(user.id);
      return {
        data: {
          user: { id: user.id, email: user.email, name: user.name },
          jwt: {
            accessToken,
            refreshToken,
          },
        },
      };
    }

    try {
      const jwt = await this.jwt.verifyAsync(user.refresh_token, {
        secret: this.config.get('JWT_SECRET'),
      });

      return {
        data: {
          user: { id: user.id, email: user.email, name: user.name },
          jwt: {
            accessToken,
            refreshToken: user.refresh_token,
          },
        },
      };
    } catch (err) {
      if (err instanceof TokenExpiredError) {
        const refreshToken = await this.signRefreshToken(user.id);

        return {
          data: {
            user: { id: user.id, email: user.email, name: user.name },
            jwt: {
              accessToken,
              refreshToken,
            },
          },
        };
      }
    }
  }

  // TODO: Add Email Verification
  async signUp(dto: SignUpDTO) {
    const userWithEmailExists = await this.prisma.user.findUnique({
      where: {
        email: dto.email,
      },
    });

    if (userWithEmailExists) {
      throw new ConflictException('User with such email already exists');
    }

    const hash = await argon2.hash(dto.password, { type: argon2.argon2id });

    const user = await this.prisma.user.create({
      data: {
        name: dto.name,
        email: dto.email,
        password: hash,
      },
      select: {
        name: true,
        email: true,
      },
    });

    return {
      data: user,
    };
  }

  async refresh(userId: string) {
    const user = await this.prisma.user.findUnique({
      where: {
        id: userId,
      },
    });

    if (!user) {
      throw new NotFoundException('User not found');
    }

    if (!user.refresh_token) {
      throw new ConflictException(
        'Refresh token is missing. Sign in to create a new refresh token',
      );
    }

    try {
      const jwt = await this.jwt.verifyAsync(user.refresh_token, {
        secret: this.config.get('JWT_SECRET'),
      });

      const accessToken = await this.jwt.signAsync(
        { id: user.id },
        { secret: this.config.get('JWT_SECRET'), expiresIn: '1h' },
      );

      return {
        data: {
          accessToken,
        },
      };
    } catch (err) {
      if (err instanceof TokenExpiredError) {
        throw new UnauthorizedException(
          'Refresh token expired. Sign in to create a new refresh token',
        );
      }
    }
  }

  private async signRefreshToken(userId: string) {
    const refreshToken = await this.jwt.signAsync(
      { id: userId },
      { secret: this.config.get('JWT_SECRET'), expiresIn: '7d' },
    );

    const updatedUser = await this.prisma.user.update({
      where: {
        id: userId,
      },
      data: {
        refresh_token: refreshToken,
      },
    });

    return refreshToken;
  }
}
